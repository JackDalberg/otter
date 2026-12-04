import { OtterBaseClient, OtterStr, OtterTransform } from "./baseclient.js";

export class OtterTextareaClient {
    base_client;

    // True content after being diffed to textarea.value.
    true_content;
    // Visible, possibly outdated content. (future content not outdated?)
    textarea;
    textarea_disabled = true;
    ready = false;

    // Takes (textarea_id string)
    constructor(textarea_id) {
        this.base_client = new OtterBaseClient();
        this.textarea = document.getElementById(textarea_id);
        this.true_content = new OtterStr(this.textarea.value);

        this.textarea.addEventListener("input", (body) => {
            this.diff();
            console.log("input recieved:", JSON.stringify(body));
        });

        this.base_client.handle("subscribe", (body) => {
            this.true_content = new OtterStr(body.document);
            this.textarea.value = body.document;

            this.ready = true;
            this.textarea_disabled = false;
        });

        this.base_client.handle("unsubscribe", () => {
            this.textarea_disabled = true;
        });

        this.base_client.handle("transforms", (body) => {
            let transforms = body.transforms;
            for (const transform of transforms) {
                this.applyTransform(transform);
            }
        });
    }

    // Takes (transform OtterTransform)
    applyTransform(transform) {
        let cursor_pos = this.textarea.selectionStart;
        let cursor_end = this.textarea.selectionEnd;
        let content = this.textarea.value;

        if (transform.position < cursor_pos) {
            cursor_pos += transform.length();
            cursor_end += transform.length();
        }

        this.true_content = this.base_client.applyTransform(content, transform);
        this.textarea.value = this.true_content.str();

        this.textarea.selectionStart = cursor_pos;
        this.textarea.selectionEnd = cursor_end;
    }
//
//    // Will extract and send a singular transform. If no change, nothing happens.
//    triggerDiff() {
//        let old_runes = this.diffed_content.codepoints();
//        let new_val = new OtterStr(this.textarea.value);
//        let new_runes = new_val.codepoints();
//
//        if (old_runes === new_runes) {
//            return;
//        }
//        this.diffed_content = new_val;
//
//        let start = 0;
//        for (; old_runes[start] === new_runes[start];) {
//            start++;
//        }
//
//        let end = 0;
//        const olen = old_runes.length;
//        const nlen = new_runes.length;
//        for (; old_runes[olen - 1 - end] === new_runes[nlen - 1 - end];) {
//            end++;
//        }
//
//        let transform = new OtterTransform(
//            start,
//            (olen - end) - start,
//            new_runes.slice(start, nlen - end),
//            0, //unknown version from my pov
//        );
//
//        this.base_client.sendTransform(transform);
//    }

    diff() {
        let from_runes = this.true_content.codepoints();
        let textarea_content = new OtterStr(this.textarea.value);
        let to_runes = textarea_content.codepoints();

        // No diff, early return
        if (from_runes === to_runes) {
            return;
        }

        let from_len = from_runes.length;
        let to_len = to_runes.length;

        // First 'start' codepoints are the same
        let start = 0;
        while (from_runes[start] === to_runes[start]) {
            start += 1;
        }

        // Last 'end' codepoints are the same
        let end = 0;
        while (from_runes[from_len - 1 - end] == to_runes[to_len - 1 - end]) {
            end += 1;
        }

        let delete_num = (from_len - end) - start;
        let insert = to_runes.slice(start, to_len - end);

        let transform = new OtterTransform(
            start,
            delete_num,
            insert,
            0, // we dont know the version from just diffing
        );

        this.true_content = textarea_content;
        this.base_client.sendTransform(transform);
    }

    // Takes (address string, websocket WebSocket)
    connect(address, websocket) {
        this.base_client.connect(address, websocket);
    }
}
