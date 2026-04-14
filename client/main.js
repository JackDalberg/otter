import { OtterTransform } from "./baseclient.js";
import { OtterTextareaClient } from "./textareaclient.js";

window.addEventListener("load", () => {
    let otac = new OtterTextareaClient("editor");
    otac.connect("ws://" + window.location.host + window.location.pathname + "room/ws");
    setTimeout(() => {
        console.log("activate transform!!");
        let helloTransform = new OtterTransform(0, 0, "hello ");
        otac.applyTransform(helloTransform);
    }, 2000);

    setTimeout(() => {
        console.log("activate transform 2!!");
        let worldTransform = new OtterTransform(6, 0, "world ");
        otac.applyTransform(worldTransform);
    }, 2250);

    setTimeout(() => {
        console.log("activate transform 3!!");
        let worldTransform = new OtterTransform(0, 5, "goodbye");
        otac.applyTransform(worldTransform);
    }, 2500);

    setTimeout(() => {
        console.log("activate transform 4!!");
        let worldTransform = new OtterTransform(8, 0, "cruel ");
        otac.applyTransform(worldTransform);
    }, 2750);
});