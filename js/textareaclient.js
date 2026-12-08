import { OtterBaseClient } from "./baseclient.js"
import { OtterStr, OtterOperation, applyOperation } from "./operation.js"

export class OtterTextareaClient {
    base_client= null;
    on_change_callback = null;
    textarea = null;

    true_content = null;

    constructor(textarea_id, addr) {
        this.textarea = document.getElementById(textarea_id);
        this.true_content = new OtterStr("");

        this.base_client = new OtterBaseClient(this);
        this.textarea.addEventListener("input", (body) => {
            this.diff();
            //console.log("input recieved:", JSON.stringify(body));
        });
    }

    onChange(callback) {
        this.on_change_callback = callback;
    }

    setContent(content) {
        this.textarea.value = content;
        this.true_content = new OtterStr(content);
    }

    setEnabled(bool) {
        this.textarea.disabled = !bool;
    }

    applyOperation(op) {
        let cursor_pos = this.textarea.selectionStart;
        let cursor_end = this.textarea.selectionEnd;

        if (op.position < cursor_pos) {
            cursor_pos += op.length() - op.delete;
            cursor_end += op.length() - op.delete;
        }

        this.true_content = applyOperation(this.true_content, op);
        this.textarea.value = this.true_content.str();

        this.textarea.selectionStart = cursor_pos;
        this.textarea.selectionEnd = cursor_end;
    }

    connect(addr) {
        this.base_client.connect(addr);
    }

    diff() {
        // Nothing to diff.
        if (this.true_content.str() === this.textarea.value) {
            return
        }

        const from_runes = this.true_content.codepoints();
        const textarea_content = new OtterStr(this.textarea.value);
        const to_runes = textarea_content.codepoints();

        const from_len = from_runes.length;
        const to_len = to_runes.length;

        // First 'start' codepoints are the same
        let start = 0;
        while (start < from_len && from_runes[start] === to_runes[start]) {
            start += 1;
        }

        // Last 'end' codepoints are the same
        let end = 0;
        while (end < from_len - start && end < to_len - start && from_runes[from_len - 1 - end] == to_runes[to_len - 1 - end]) {
            end += 1;
        }

        const delete_num = (from_len - end) - start;
        const insert = to_runes.slice(start, to_len - end);

        const op = new OtterOperation(
            start,
            delete_num,
            insert,
        );

        this.true_content = textarea_content;
        this.on_change_callback(op);
    }

}
