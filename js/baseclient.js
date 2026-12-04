// Lazy string class since calculations are done on codepoints
export class OtterStr {
    _str;
    _codepoints;

    // Takes (any_str OtterStr | String | string | Array | undefined)
    constructor(any_str) {
        if (any_str instanceof OtterStr) {
            this._str = any_str.str;
            this._codepoints = any_str.codepoints;
        } else if (any_str instanceof String) {
            this._str = any_str.toString;
        } else if (typeof any_str === "string") {
            this._str = any_str;
        } else if (any_str instanceof Array) {
            this._codepoints = any_str;
        } else if (any_str === undefined) {
            this._str = "";
        } else {
            throw new Error("unknown type passed to OtterStr()", { cause: "type=" + typeof any_str });
        }
    }

    str() {
        if (this._str === undefined) {
            this._str = this._codepoints.join('');
        }
        return this._str;
    }

    codepoints() {
        if (this._codepoints === undefined) {
            this._codepoints = [...this._str];
        }
        return this._codepoints;
    }

    length() {
        return this.codepoints().length;
    }
}

export class OtterTransform {
    position = 0;
    delete = 0;
    insert;
    version = 0;

    // Takes (position, _delete int, insert string | OtterStr, version int)
    constructor(position, _delete, insert, version) {
        this.position = position;
        this.delete = _delete;
        if (insert instanceof OtterStr) {
            this.insert = insert
        } else {
            this.insert = new OtterStr(insert);
        }
        this.version = version
    }

    length() {
        return this.insert.length()
    }
}

class OtterAction {
    send;
    apply;
    error;
    constructor() { }
}

export class OtterDocumentManager {
    STATE = Object.freeze({
        READY: "ready",
        BUFFERING: "buffering",
        SENDING: "sending",
    });
    cur_state = this.STATE.READY;

    client_version = 0;
    server_version = 0;

    unapplied = [];
    unsent = [];
    cur_transform;

    // Takes (version int)
    constructor(version) {
        if (version !== undefined) {
            this.server_version = version;
            this.client_version = version;
        }
    }

    printState() {
        let msg = "state: " + this.cur_state;
        msg += "\nclient_version:" + this.client_version;
        msg += "\nserver_version: " + this.server_version;
        msg += "\nunapplied: " + JSON.stringify(this.unapplied);
        msg += "\nunsent: " + JSON.stringify(this.unsent);
        return msg
    }

    // Takes []~OtterTransforms
    // Returns []OtterTransforms
    validateTransforms(transforms) {
        let valid_transforms = [];
        for (const transform of transforms) {
            let valid = new OtterTransform();

            if (typeof transform.position !== "number") {
                valid.position = parseInt(transform.position);
            } else {
                valid.position = transform.position;
            }

            if (typeof transform.delete !== "number") {
                valid.delete = parseInt(transform.delete);
            } else {
                valid.delete = transform.delete;
            }

            if (typeof transform.version !== "number") {
                valid.version = parseInt(transform.version);
            } else {
                valid.version = transform.version;
            }

            if (!(transform.insert instanceof OtterStr)) {
                valid.insert = new OtterStr(transform.insert);
            } else {
                valid.insert = transform.insert
            }

            valid_transforms.push(valid);
        }
        return valid_transforms;
    }

    // Takes (first, second OtterTransform)
    // Returns (merged OtterTransform, ok bool)
    combineTransforms(first, second) {
        if (first === null) {
            return [second, true];
        }
        if (!(first instanceof OtterTransform) || !(second instanceof OtterTransform)) {
            return [second, false];
        }

        let combined = new OtterTransform();
        if (first.position + first.length() == second.position) {
            combined.position = first.position;
            combined.delete = first.delete + second.delete;
            combined.insert = new OtterStr(first.insert.str() + second.insert.str());
        } else if (first.position == second.position) {
            combined.position = first.position
            let excess = Math.max(0, second.delete - first.length());
            let overlap = second.delete - excess;

            combined.delete = first.delete + excess;
            combined.insert = new OtterStr(second.insert.codepoints()
                .concat(first.codepoints().slice(overlap))
            );
        } else if ((first.position < second.position) && (second.position < first.position + first.length())) {
            // 0 < offset < first.length()
            let offset = second.position - first.position;
            combined.position = first.position;
            combined.delete = first.delete + Math.max(0, second.delete - first.length());
            combined.insert = new OtterStr(first.codepoints().slice(0, offset)
                .concat(second.codepoints(),
                    first.codepoints().slice(offset + Math.min(second.delete, first.length() - offset))
                )
            );
        } else {
            return [second, false];
        }
        return [combined, true];
    }

    // Takes (unapplied, unsent OtterTransform)
    // Returns [fixed_unapplied, fixed_unsent OtterTransform]
    rectifyTransforms(unapplied, unsent) {
        const swapped = unapplied.position > unsent.position;
        let [earlier, later] = [unapplied, unsent];
        if (swapped) {
            earlier = unsent;
            later = unapplied;
        }

        if (earlier.delete == 0) {
            later.position += earlier.length();
        } else if (earlier.delete + earlier.position <= later.position) {
            later.position += earlier.length() - earlier.delete;
        } else {
            const offset = later.position - earlier.position;
            const excess = Math.max(0, earlier.delete - offset);

            if (excess > later.delete) {
                earlier.delete += later.length() - later.delete;
                earlier.insert = new OtterStr(earlier.insert.codepoints().concat(later.insert.codepoints()));
            } else {
                earlier.delete = offset;
            }
            later.delete = Math.max(0, later.delete - excess)
            later.position = earlier.pos + earlier.length();
        }

        if (swapped) {
            return [later, earlier];
        }
        return [earlier, later];
    }

    // Returns (action OtterAction)
    resolveState() {
        let action = new OtterAction();
        if ((this.cur_state == this.STATE.BUFFERING) &&
            (this.client_version + this.unapplied.length > this.server_version)) {

            this.client_version += this.unapplied.length;
            let colliding = [this.cur_transform].concat(this.unsent);
            let unapplied = this.unapplied;
            this.unapplied = [];

            let fixed_unapplied = [];
            let fixed_colliding = [];
            for (u of unapplied) {
                for (c of colliding) {
                    let [fixed_un, fixed_col] = this.rectifyTransforms(u, c);
                    fixed_unapplied.push(fixed_un);
                    fixed_colliding.push(fixed_col);
                }
                colliding = fixed_colliding;
                fixed_colliding = [];
            }

            this.cur_transform = null;

            while (this.unsent.length > 0) {
                let ok = false;
                [this.cur_transform, ok] = this.combineTransforms(this.cur_transform, this.unsent[0]);
                if (!ok) {
                    break;
                }
                this.unsent.shift();
            }

            action.apply = fixed_unapplied;
            if (this.cur_transform !== null) {
                this.cur_transform.version = this.client_version + 1;
                this.cur_state = this.STATE.SENDING;
                action.send = this.cur_transform;
            } else {
                this.cur_state = this.STATE.READY;
            }
            console.log("state has been resolved")
        }
        return action;
    }

    // Takes (version int)
    // Returns (action OtterAction)
    correct(version) {
        if (this.cur_state === this.STATE.SENDING) {
            this.server_version = version;
            this.cur_state = this.STATE.BUFFERING;
            return this.resolveState();
        }
        let action = new OtterAction();
        action.error = "recieved 'correct' action unexpectedly";
        return action;
    }

    // Takes (transform OtterTransform)
    // Returns (action OtterAction)
    submit(transform) {
        let action = new OtterAction();
        if (!(transform instanceof OtterTransform)) {
            action.error = "error OtterDocumentManager.submit() was given a non transform:" + JSON.stringify(transform);
            return action;
        }

        if (this.cur_state === this.STATE.READY) {
            this.cur_state = this.STATE.SENDING;
            transform.version = this.client_version + 1;
            this.client_version += 1;
            this.cur_transform = transform;
            action.send = transform;
        } else {
            this.unsent = this.unsent.concat(transform);
        }
        return action;
    }

    // Takes (transforms []OtterTransforms)
    // Returns (action OtterAction)
    receive(transforms) {
        let action = new OtterAction();
        const expected_version = this.client_version + this.unapplied.length + 1;
        if ((transforms.length > 0) && (transforms[0].version !== expected_version)) {
            action.error = "Received wrong transform version. got=" + transforms[0].version + ", want=" + expected_version;
            return action;
        }

        switch (this.cur_state) {
            case this.STATE.READY:
                this.client_version += transforms.length;
                action.apply = transforms;
                break;

            case this.STATE.BUFFERING:
                this.unapplied = this.unapplied.concat(transforms);
                action = this.resolveState();
                break;

            case this.STATE.SENDING:
                this.unapplied = this.unapplied.concat(transforms);
                break;
        }
        return action
    }
}

export class OtterBaseClient {
    // Otter event types
    EVENT_TYPE = Object.freeze({
        CONNECT: "connect",
        DISCONNECT: "disconnect",
        ERROR: "error",
        MESSAGE: "message",
        SUBSCRIBE: "subscribe",
        UNSUBSCRIBE: "unsubscribe",
    });
    // Message event types
    MSG_TYPE = Object.freeze({
        SUBSCRIBE: "subscribe",
        UNSUBSCRIBE: "unsubscribe",
        TRANSFORMS: "transforms",
        CORRECTION: "correction",
    });

    websocket = null;
    document_manager = null;

    event_handlers = {};
    one_time_event_handlers = {};

    constructor() {
        this.document_manager = new OtterDocumentManager(-1);
    }

    // Takes (event_name string, callback func(any))
    handle(event_name, callback) {
        if (typeof callback !== "function") {
            throw new Error("callback must be a function passed to OtterBaseClient.handle()", { cause: "type=" + typeof callback });
        }
        if (this.event_handlers[event_name] === undefined) {
            this.event_handlers[event_name] = [];
        }
        this.event_handlers[event_name].push((args) => { callback(args) })
    }

    // Takes (event_name string, callback func(any))
    handleOnce(event_name, callback) {
        if (typeof callback !== "function") {
            throw new Error("callback must be a function passed to OtterBaseClient.handleOnce()", { cause: "type=" + typeof callback });
        }
        if (this.one_time_event_handlers[event_name] === undefined) {
            this.one_time_event_handlers[event_name] = [];
        }
        this.one_time_event_handlers[event_name].push((args) => { callback(args) });
    }

    // Takes (event_name string)
    clearHandlers(event_name) {
        this.event_handlers[event_name] = [];
        this.one_time_event_handlers[event_name] = [];
    }

    // Takes (event_name string, args any)
    dispatchEvent(event_name, args) {
        console.log("dispatching event: `%s`\nwith args: %s", event_name, JSON.stringify(args))
        var handlers = this.event_handlers[event_name];
        if (handlers !== undefined && handlers instanceof Array) {
            for (const handler of handlers) {
                handler(args);
            }
        } else {
            console.log("does not respond to event type: '" + String(event_name) + "'")
        }

        var one_time_handlers = this.one_time_event_handlers[event_name];
        if (one_time_handlers !== undefined && handlers instanceof Array) {
            for (const handler of one_time_handlers) {
                handler(args);
            }
            // Make sure to clear the one_time_handlers after being triggered
            this.one_time_event_handlers[event_name] = [];
        }
    }

    // Takes (content OtterStr, transform OtterTransform)
    // Returns (new_content OtterStr)
    applyTransform(content, transform) {
        if (!(content instanceof OtterStr)) {
            content = new OtterStr(content);
        }
        if (!(transform instanceof OtterTransform)) {
            transform = new OtterTransform(transform.position, transform.delete, transform.insert, transform.version);
        }
        if (transform.position + transform.delete > content.length()) {
            throw new Error("transform out of range", { cause: String(transform) + "> content.length=" + String(content.length()) });
        }
        const first = content.codepoints().slice(0, transform.position);
        const last = content.codepoints().slice(transform.position + transform.delete);
        const new_content = new OtterStr(first.concat(transform.insert.codepoints(), last));
        return new_content;
    }

    // Takes (address string, websocket WebSocket)
    connect(address, websocket) {
        if (websocket !== undefined) {
            this.websocket = websocket;
        } else {
            this.websocket = new WebSocket(address);
        }
        this.registerWebsocketCallbacks();
    }

    registerWebsocketCallbacks() {
        this.websocket.addEventListener("open", (args) => {
            this.dispatchEvent(this.EVENT_TYPE.CONNECT, args);
        });
        this.websocket.addEventListener("close", (args) => {
            this.dispatchEvent(this.EVENT_TYPE.DISCONNECT, args);
        });
        this.websocket.addEventListener("error", (args) => {
            this.dispatchEvent(this.EVENT_TYPE.ERROR, { error: { type: "Websocket Error", message: args } });
        });
        this.websocket.addEventListener("message", (message) => {
            console.log("websocket received message: %s", JSON.stringify(message));
            let parsed = JSON.parse(message.data);
            this.processMessage(parsed);

        });
    }

    // Takes (message {type: , body: })
    // Returns (error string | undefined)
    processMessage(message) {
        if (typeof message.type !== "string") {
            console.log(JSON.stringify(message));
            return "error processMessage() sent message without message.type";
        }

        if (typeof message.body !== "object") {
            console.log(JSON.stringify(message));
            return "error processMessage() sent message without message.body";
        }

        let body = message.body;
        let action, action_err;
        console.log("BaseClient.processMessage(body: %s)", JSON.stringify(body))
        switch (message.type) {
            case this.MSG_TYPE.SUBSCRIBE:
                this.document_manager = new OtterDocumentManager(body.version);
                this.dispatchEvent(this.EVENT_TYPE.SUBSCRIBE, body);
                break;

            case this.MSG_TYPE.UNSUBSCRIBE:
                this.document_manager = null;
                this.dispatchEvent(this.EVENT_TYPE.UNSUBSCRIBE, body);
                break;

            case this.MSG_TYPE.TRANSFORMS:
                let transforms = body.transforms;
                let validated = this.document_manager.validateTransforms(transforms);
                console.log(validated)
                action = this.document_manager.receive(validated);
                action_err = this.doAction(action);
                if (action_err !== undefined) {
                    console.log("transforms message error: ", action_err);
                }
                break;

            case this.MSG_TYPE.CORRECTION:
                action = this.document_manager.correct(body.version);
                action_err = this.doAction(action);
                if (action_err !== undefined) {
                    console.log("correction message error: ", err);
                }
                break;
        }
    }

    // Takes (action OtterAction)
    // Returns (error string | undefined)
    doAction(action) {
        if (!(action instanceof OtterAction)) {
            return "error doAction() received an unexpected action" + JSON.stringify(action);
        }
        console.log("BaseClient.doAction()", JSON.stringify(action))
        console.log(this.document_manager.printState());

        if (action.error !== undefined) {
            return action.error;
        }

        if (action.apply !== undefined) {
            this.dispatchEvent(this.MSG_TYPE.TRANSFORMS, { transforms: action.apply });
        }

        // Maybe need to make a way to turn .apply/.send into json
        if (action.send !== undefined) {
            if (!(action.send.insert instanceof OtterStr)) {
                console.log("action.send.insert not OtterStr: %s", typeof action.send.insert)
            }

            this.websocket.send(JSON.stringify({
                "type": "transforms",
                "body": {
                    "transform": {
                        "version": action.send.version,
                        "delete": action.send.delete,
                        "insert": action.send.insert.str(),
                        "position": action.send.position,
                    },
                }
            }));
        }
    }

    // Takes (transform OtterTransform)
    sendTransform(transform) {
        console.log("Base.sendTransform(%s)", JSON.stringify(transform));
        let valid_transforms = this.document_manager.validateTransforms([transform]);
        if (valid_transforms.length == 0) {
            console.log("Base.sendTransform(): err validating transform");
            return;
        }
        let valid = valid_transforms[0];
        let action = this.document_manager.submit(valid);
        let err = this.doAction(action);
        if (err !== undefined) {
            console.log("failed to submit transform: %s", err);
        }
    }
}
