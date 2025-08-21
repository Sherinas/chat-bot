let ws = new WebSocket("ws://localhost:8080/ws");

ws.onmessage = function(event) {
    let chatBox = document.getElementById("chat-box");
    chatBox.innerHTML += "<p><b>AI:</b> " + event.data + "</p>";
};

function sendMessage() {
    let input = document.getElementById("msg");
    ws.send(input.value);
    let chatBox = document.getElementById("chat-box");
    chatBox.innerHTML += "<p><b>You:</b> " + input.value + "</p>";
    input.value = "";
}
