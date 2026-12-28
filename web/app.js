const form = document.getElementById("lab-form");
const button = document.getElementById("generate-btn");
const status = document.getElementById("status");

form.addEventListener("submit", async (event) => {
    event.preventDefault();

    const url = document.getElementById("article-url").value;

    button.disabled = true;
    button.textContent = "Generating...";
    status.textContent = "Creating your learning environment...";

    try {
        const response = await fetch("/api/labs", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ url })
        });

        if (!response.ok) {
            throw new Error(await response.text());
        }

        const session = await response.json();

        // Redirect to the lab dashboard
        window.location.href =
            "/lab.html?id=" + encodeURIComponent(session.id);

    } catch (error) {
        status.textContent = error.message;

    } finally {
        button.disabled = false;
        button.textContent = "Generate Lab";
    }
});