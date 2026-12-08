import { OtterOperation, transformOperationPair, composeOperations } from "./operation.js"

export class OtterBaseClient {
    MsgType = Object.freeze({
        Snapshot: "snapshot",
        Operation: "operation",
        Ack: "ack",
        Error: "error",
    });

    adapter = undefined;
    ws = null;

    // Document state.
    client_id = 0;
    version = 0;
    next_op_number = 0;
    in_flight = null;
    op_buffer = [];


    constructor(adapter) {
        for (const method of ["setContent", "applyOperation", "onChange"]) {
            if (typeof adapter?.[method] !== "function") {
                throw new TypeError(`adapter must implement ${method}()`)
            }
        }
        adapter.onChange((op) => { this.applyLocal(op) });
        this.adapter = adapter;
    }

    connect(addr) {
        this.adapter.setEnabled?.(false);
        this.ws = new WebSocket(addr);
        this.ws.addEventListener("message", (e) => {
            //console.log("websocket received message: %s", JSON.stringify(e.data));
            this._handleMessage(JSON.parse(e.data));

        });
        this.ws.addEventListener("close", (e) => this.adapter.setEnabled?.(false));
        console.log("client connected to server");
    }

    disconnect() {
        if (this.ws === null) {
            return;
        }
        this.ws.close(1000, "client disconnect");
        this.ws = null;
        this.adapter.setEnabled?.(false);
    }

    applyLocal(op) {
        op.id = this.client_id;
        if (this.in_flight === null) {
            this._sendOp(op);
            return;
        }
        if (this.op_buffer.length > 0) {
            let [combined, ok] = composeOperations(this.op_buffer.at(-1), op)
            if (ok) {
                this.op_buffer[this.op_buffer.length - 1] = combined;
                return;
            }
        }
        this.op_buffer.push(op);
    }

    _handleMessage(message) {
        if (typeof message.type !== "string") {
            console.log("error processMessage() sent message without message.type: " + JSON.stringify(message));
        return;
        }

        if (typeof message.body !== "object") {
            console.log("error processMessage() sent message without message.body: " + JSON.stringify(message));
            return;
        }

        let body = message.body;
        //console.log("BaseClient.processMessage(type: %s, body: %s)", JSON.stringify(message.type), JSON.stringify(body))
        switch (message.type) {
        case this.MsgType.Snapshot:
            this._handleSnapshot(body);
            break;

        case this.MsgType.Operation:
            this._handleRemoteOp(body);
            break;

        case this.MsgType.Ack:
            this._handleAck(body)
            break;

        case this.MsgType.Error:
            this.adapter.onError?.(body);
            console.log("server error: %s", body.message);
            break;
        }
    }

    _handleRemoteOp(body) {
        let remote = new OtterOperation(body.position, body.delete, body.insert, body.id);
        if (this.in_flight !== null) {
            [this.in_flight, remote] = transformOperationPair(this.in_flight, remote);
        }
        for (let i = 0; i < this.op_buffer.length; i++) {
            [this.op_buffer[i], remote] = transformOperationPair(this.op_buffer[i], remote); 
        }
        this.version = body.server_version + 1;
        this.adapter.applyOperation(remote);
    }

    _handleSnapshot(body) {
        // Set state.
        this.client_id = body.client_id;
        this.version = body.version;
        this.in_flight = null;
        this.op_buffer = [];

        this.adapter.setContent(body.content);
        this.adapter.setEnabled?.(true);
    }

    _handleAck(body) {
        this.in_flight = null;
        this.version = body.server_version + 1;
        if (this.op_buffer.length > 0) {
            this._sendOp(this.op_buffer.shift());
        }
    }

    _sendOp(op) {
        this.in_flight = op;
        this.next_op_number += 1;
        this.ws.send(JSON.stringify({
            type: this.MsgType.Operation,
            body: {
                id: this.client_id,
                client_version: this.version,
                op_number: this.next_op_number,
                position: op.position,
                delete: op.delete,
                insert: op.insert.str(),
            },
        }));
    }
}
