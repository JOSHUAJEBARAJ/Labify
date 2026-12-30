const form = document.getElementById("lab-form");
const button = document.getElementById("generate-btn");
const status = document.getElementById("status");

function setBusy(busy) {
    button.disabled = busy;
    button.textContent = busy ? "Generating..." : "Generate Lab";
}

function showLab(id) {
    const link = document.createElement("a");
    link.href = "/lab.html?id=" + encodeURIComponent(id);
    link.textContent = "Open your lab →";
    status.replaceChildren(link);
    return link;
}

async function checkProgress(redirect) {
    for (;;) {
        const response = await fetch("/api/lab-creation", {cache: "no-store"});
        if (response.status === 204) {
            status.textContent = redirect ? "Lab creation was interrupted. Please try again." : "";
            return;
        }
        if (!response.ok) {
            throw new Error("Couldn’t check progress. Reload this page to reconnect.");
        }

        const job = await response.json();
        if (job.error) {
            status.textContent = job.error;
            return;
        }
        if (job.id) {
            const link = showLab(job.id);
            if (redirect) window.location.assign(link.href);
            return;
        }

        status.textContent = job.stage;
        redirect = true;
        await new Promise(resolve => setTimeout(resolve, 3000));
    }
}

async function createLab(url) {
    status.textContent = "Starting your lab…";
    const response = await fetch("/api/labs", {
        method: "POST",
        headers: {"Content-Type": "application/json", "Prefer": "respond-async"},
        body: JSON.stringify({url})
    });
    if (response.status === 202) {
        await checkProgress(true);
    } else if (response.ok) {
        const session = await response.json();
        window.location.assign(showLab(session.id).href);
    } else if (response.status === 504 || response.status === 429) {
        const message = await response.text();
        await checkProgress(false);
        if (!status.textContent) status.textContent = message;
    } else {
        throw new Error(await response.text());
    }
}

async function run(action) {
    setBusy(true);
    try {
        await action();
    } catch (error) {
        status.textContent = error.message;
    } finally {
        setBusy(false);
    }
}

form.addEventListener("submit", event => {
    event.preventDefault();
    const url = document.getElementById("article-url").value;
    run(() => createLab(url));
});

// Reconnect after a refresh without submitting another generation request.
run(() => checkProgress(false));
