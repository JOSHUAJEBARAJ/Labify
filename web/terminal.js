function connectTerminal(sessionID) {
    const status = document.getElementById("terminal-status");

    const terminal = new Terminal({
        cursorBlink: true,
        fontSize: 13,
        rows: 24,
        cols: 80,
        disableStdin: true,
        theme: {
            background: "#0b1120",
            foreground: "#e2e8f0"
        }
    });

    terminal.open(document.getElementById("terminal"));

    const protocol =
        window.location.protocol === "https:" ? "wss:" : "ws:";

    const endpoint =
        `${protocol}//${window.location.host}` +
        `/api/labs/${encodeURIComponent(sessionID)}/terminal`;

    const socket = new WebSocket(endpoint);

    socket.binaryType = "arraybuffer";

    const encoder = new TextEncoder();

    socket.onopen = () => {
        status.textContent = "Connected";
        terminal.options.disableStdin = false;
        terminal.focus();
    };

    socket.onmessage = (event) => {
        terminal.write(new Uint8Array(event.data));
    };

    terminal.onData((data) => {
        if (socket.readyState === WebSocket.OPEN) {
            socket.send(encoder.encode(data));
        }
    });

    socket.onclose = () => {
        status.textContent = "Disconnected";
        terminal.options.disableStdin = true;
    };

    socket.onerror = () => {
        status.textContent = "Connection error";
    };

    window.addEventListener("pagehide", () => {
        socket.close();
    });
}