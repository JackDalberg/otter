import { OtterBaseClient, OtterStr } from "./baseclient.js";

export class OtterTextareaClient {
    base_client;

    // True underlying content according to server.
    server_content;
    // Visible, possibly outdated content.
    textarea;
    textarea_disabled = true;
    ready = false;


    constructor(textarea_id) {
        this.base_client = new OtterBaseClient();
        this.textarea = document.getElementById(textarea_id);
        this.server_content = new OtterStr(this.textarea.value);

        this.textarea.addEventListener("input", (body) => {
            this.triggerDiff();
            console.log("input recieved:", JSON.stringify(body))
        });

        this.base_client.handle("subscribe", (body) => {
            this.server_content = new OtterStr(body.document.content);
            this.textarea.value = body.document.content;

            this.ready = true;
            this.textarea_disabled = false;
        });
        
        this.base_client.handle("unsubscribe", () => {
            this.textarea_disabled = true;
        });

        this.base_client.handle("transforms", (body) => {
            let transforms = body.transforms;
            for (const transform of transforms) {
                this.applyTransform(transform)
            }
        });
    }
    
    applyTransform(transform) {
        let cursor_pos = this.textarea.selectionStart;
        let cursor_end = this.textarea.selectionEnd;
        let content = this.textarea.value;

        if (transform.position < cursor_pos) {
            cursor_pos += transform.length();
            cursor_end += transform.length();
        }

        this.server_content = this.base_client.applyTransform(content, transform);
        this.textarea.value = this.server_content.str();

        this.textarea.selectionStart = cursor_pos;
        this.textarea.selectionEnd = cursor_end;
    }

    triggerDiff() {
        const old_content = this.server_content;
        const new_content = new OtterStr(this.textarea.value);
    }

    connect(address, websocket) {
        this.base_client.connect(address, websocket)
    }
}