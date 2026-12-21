import { OtterHighlightClient } from "./highlightclient.js";

window.addEventListener("load", () => {
    let otac = new OtterHighlightClient("editor");
    let ws_addr = new URL("ws://" + window.location.host + "/ws/" + window.location.pathname.split("/").pop());
    const params = new URLSearchParams(window.location.search);
    const password = params.get("password");
    ws_addr.searchParams.set("password", password);
    otac.connect(ws_addr);
});
