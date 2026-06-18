import { OtterTransform } from "./baseclient.js";
import { OtterTextareaClient } from "./textareaclient.js";

window.addEventListener("load", () => {
    let otac = new OtterTextareaClient("editor");
    otac.connect("ws://" + window.location.host + window.location.pathname + "room/ws");
    otac.base_client.handle("connect", () =>
        otac.base_client.websocket.send(JSON.stringify({
            type: "subscribe",
            body: {},
        }))
    );
    // setTimeout(() => {
    //     let helloTransform = new OtterTransform(0, 0, "hello ");
    //     otac.base_client.dispatchEvent(otac.base_client.MSG_TYPE.TRANSFORMS,
    //          {"transforms": [helloTransform]});
    // }, 2000);

    // setTimeout(() => {
    //     let worldTransform = new OtterTransform(6, 0, "world ");
    //     otac.base_client.dispatchEvent(otac.base_client.MSG_TYPE.TRANSFORMS,
    //          {"transforms": [worldTransform]});
    // }, 2250);

    // setTimeout(() => {
    //     let worldTransform = new OtterTransform(0, 5, "goodbye");
    //     otac.base_client.dispatchEvent(otac.base_client.MSG_TYPE.TRANSFORMS,
    //          {"transforms": [worldTransform]});
    // }, 2500);

    // setTimeout(() => {
    //     let worldTransform = new OtterTransform(8, 0, "cruel ");
    //     otac.base_client.dispatchEvent(otac.base_client.MSG_TYPE.TRANSFORMS,
    //          {"transforms": [worldTransform]});
    // }, 2750);
});
