import { OtterHighlightClient } from "./highlightclient.js";

window.addEventListener("load", () => {
    let otac = new OtterHighlightClient("editor");
    otac.connect("ws://" + window.location.host + "/ws");
});
