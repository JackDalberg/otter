import { OtterTextareaClient } from "./textareaclient.js";

window.addEventListener("load", () => {
    let otac = new OtterTextareaClient("editor");
    otac.connect("ws://" + window.location.host + "/ws");
    // setTimeout(() => {
    //     let helloTransform = new OtterTransform(0, 0, "hello ");
    //     otac.base_client.dispatchEvent(otac.base_client.MSG_TYPE.TRANSFORMS,
    //          {"transforms": [helloTransform]});
    // }, 2000);
});
