function connectTerminal(sessionID) {
    const status = document.getElementById("terminal-status");

    const terminal = new Terminal({
        cursorBlink: true,
        fontSize: 14,
        disableStdin: true,
        theme: {
            background: "#0b1120",
            foreground: "#e2e8f0"
        }
    });

    const container = document.getElementById("terminal");
    const panel = container.closest(".terminal-panel");
    const expand = document.getElementById("expand-terminal");
    terminal.open(container);

    // Measure the rendered grid so zoom and font metrics are reflected in the PTY.
    const screen = container.querySelector(".xterm-screen");
    const viewport = container.querySelector(".xterm-viewport");
    function fit() {
        const {width, height} = screen.getBoundingClientRect();
        if (!width || !height) return;
        const cols = Math.floor(viewport.clientWidth * terminal.cols / width);
        const rows = Math.floor(container.clientHeight * terminal.rows / height);
        terminal.resize(Math.max(2, cols), Math.max(1, rows));
    }
    fit();

    function setExpanded(expanded) {
        panel.classList.toggle("expanded", expanded);
        expand.setAttribute("aria-expanded", String(expanded));
        expand.textContent = expanded ? "Exit full screen" : "Full screen";
        terminal.focus();
    }
    expand.addEventListener("click", () => setExpanded(!panel.classList.contains("expanded")));
    document.addEventListener("keydown", event => {
        if (event.key === "Escape" && panel.classList.contains("expanded")) {
            event.preventDefault();
            event.stopPropagation();
            setExpanded(false);
        }
    }, true);

    const protocol =
        window.location.protocol === "https:" ? "wss:" : "ws:";

    const endpoint =
        `${protocol}//${window.location.host}` +
        `/api/labs/${encodeURIComponent(sessionID)}/terminal?rows=${terminal.rows}&cols=${terminal.cols}`;

    const socket = new WebSocket(endpoint);

    socket.binaryType = "arraybuffer";

    const encoder = new TextEncoder();

    // Text frames carry dimensions. Keystrokes stay binary.
    function sendSize() {
        if (socket.readyState === WebSocket.OPEN) {
            socket.send(JSON.stringify({rows: terminal.rows, cols: terminal.cols}));
        }
    }
    terminal.onResize(sendSize);
    const observer = new ResizeObserver(fit);
    observer.observe(container);

    socket.onopen = () => {
        sendSize();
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
        observer.disconnect();
        socket.close();
    });
}