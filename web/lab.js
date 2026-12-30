const params = new URLSearchParams(window.location.search);
const sessionID = params.get("id");

let session = null;
let currentExercise = null;
const conversations = new Map();
const validationErrors = new Map();
const hintsUsed = new Map();

let tutorBusy = false;
let validationBusy = false;
let endingLab = false;

// --------------------
// API helpers
// --------------------

function exerciseEndpoint(exerciseID, action) {
    return `/api/labs/${encodeURIComponent(sessionID)}` +
        `/exercises/${encodeURIComponent(exerciseID)}/${action}`;
}

async function requestJSON(endpoint, options = {}) {
    const response = await fetch(endpoint, options);

    if (!response.ok) {
        throw new Error(await response.text());
    }

    return response.json();
}

// --------------------
// Session loading
// --------------------

async function loadLab() {
    const status = document.getElementById("lab-status");

    try {
        if (!sessionID) {
            throw new Error("Missing session ID");
        }

        session = await requestJSON(
            `/api/labs/${encodeURIComponent(sessionID)}`
        );

        document.getElementById("lab-title").textContent =
            session.spec.title;

        renderProgress();

        const firstIncomplete = session.spec.exercises.find(
            exercise => !session.progress[exercise.id]?.completed
        );

        // Accept older links such as #Labs/2 as well as #exercise/2.
        const number = window.location.hash.split("/")[1];
        const exercises = session.spec.exercises;
        selectExercise(exercises[Number(number) - 1] || firstIncomplete || exercises[0]);

        document.getElementById("workspace").hidden = false;

        document.getElementById("end-lab-btn").disabled = false;

        status.hidden = true;

        connectTerminal(sessionID);

    } catch (error) {
        status.hidden = false;
        status.textContent = error.message;
    }
}

// --------------------
// Exercise navigation
// --------------------

function renderExercises() {
    const list = document.getElementById("exercise-list");
    list.replaceChildren();

    for (const [index, exercise] of session.spec.exercises.entries()) {
        const button = document.createElement("button");
        button.className = "exercise-item";
        const completed = session.progress[exercise.id]?.completed;
        button.textContent = (completed ? "✓ " : "") + (index + 1) + ". " + exercise.title;
        if (exercise.id === currentExercise.id) {
            button.classList.add("active");
            button.setAttribute("aria-current", "step");
        }
        button.addEventListener("click", () => selectExercise(exercise));
        list.appendChild(button);
    }
}

function renderLabSteps(steps) {
    const list = document.getElementById("lab-steps");
    list.replaceChildren();
    for (const step of steps) {
        const item = document.createElement("li");
        const command = document.createElement("code");
        const observation = document.createElement("p");
        command.textContent = step.command;
        observation.textContent = step.observation;
        item.append(step.instruction, command, observation);
        list.appendChild(item);
    }
}

function selectExercise(exercise) {
    currentExercise = exercise;
    const index = session.spec.exercises.indexOf(exercise);
    history.replaceState(null, "", "#exercise/" + (index + 1));

    const title = document.getElementById("exercise-title");
    title.textContent = exercise.title;
    document.getElementById("exercise-concept").textContent = exercise.concept;

    const steps = exercise.lab_steps || [];
    document.getElementById("practice").hidden = steps.length === 0;
    renderLabSteps(steps);

    document.getElementById("task-label").textContent =
        exercise.answer_file ? "Challenge" : "Instructions";
    const problem = document.getElementById("challenge-title");
    problem.hidden = !exercise.challenge_title;
    problem.textContent = exercise.challenge_title || "";

    const instructions = document.getElementById("exercise-instructions");
    instructions.replaceChildren();
    for (const instruction of exercise.instructions) {
        const item = document.createElement("li");
        item.textContent = instruction;
        instructions.appendChild(item);
    }

    document.getElementById("submission").hidden = !exercise.answer_file;
    document.getElementById("answer-file").textContent = exercise.answer_file || "";
    document.getElementById("tutor-question").value = "";

    renderExercises();
    renderEvaluation();
    renderConversation();
    if (!document.getElementById("workspace").hidden) {
        title.focus({preventScroll: true});
        if (title.getBoundingClientRect().top < 0) title.scrollIntoView({block: "start"});
    }
}

function renderNextExercise() {
    const button = document.getElementById("next-exercise");
    const exercises = session.spec.exercises;
    const next = exercises[exercises.indexOf(currentExercise) + 1];
    const passed = session.progress[currentExercise.id]?.completed;
    button.hidden = !passed || !next;
    if (!button.hidden) {
        button.textContent = "Next: " + next.title;
        button.onclick = () => selectExercise(next);
    }
}

// --------------------
// Progress tracking
// --------------------

function renderProgress() {
    const total = session.spec.exercises.length;

    const completed = Object.values(session.progress)
        .filter(progress => progress.completed).length;

    document.getElementById("progress").textContent =
        `${completed} / ${total} exercises completed`;

    document.getElementById("progress-bar").style.width =
        `${total ? completed / total * 100 : 0}%`;
}

// --------------------
// Exercise validation
// --------------------

async function validateExercise() {
    if (!currentExercise || validationBusy || endingLab) {
        return;
    }

    const exerciseID = currentExercise.id;

    const button = document.getElementById("validate-btn");

    validationBusy = true;

    button.disabled = true;
    button.textContent = "Checking...";

    validationErrors.delete(exerciseID);

    try {
        const data = await requestJSON(
            exerciseEndpoint(exerciseID, "validate"),
            {
                method: "POST"
            }
        );

        // Update progress
        for (const progress of data.progress.exercises) {
            session.progress[progress.exercise_id] = progress;
        }

        // Store the latest evaluation
        session.evaluations ??= {};
        session.evaluations[exerciseID] = data.result;

        renderProgress();
        renderExercises();

    } catch (error) {
        validationErrors.set(exerciseID, error.message);

    } finally {
        validationBusy = false;

        button.disabled = endingLab;
        button.textContent = "Check Answer";

        renderEvaluation();
    }
}

function renderEvaluation() {
    renderNextExercise();
    const element = document.getElementById(
        "validation-result"
    );

    const exerciseID = currentExercise.id;

    const error = validationErrors.get(exerciseID);

    if (error) {
        element.hidden = false;
        element.className = "validation-failed";
        element.textContent = error;
        return;
    }

    const evaluation =
        session.evaluations?.[exerciseID];

    if (!evaluation) {
        element.hidden = true;
        return;
    }

    element.hidden = false;

    element.className = evaluation.passed
        ? "validation-passed"
        : "validation-failed";

    if (!evaluation.passed && !evaluation.expected_output && evaluation.message) {
        element.textContent = evaluation.message;
        return;
    }

    element.textContent =
        (evaluation.passed
            ? "✓ Exercise passed!"
            : "✗ Exercise failed") +
        `\n\nExpected: ${evaluation.expected_output}` +
        `\nActual: ${evaluation.actual_output}` +
        (evaluation.stderr
            ? `\nError: ${evaluation.stderr}`
            : "");
}

// --------------------
// Tutor conversation
// --------------------

function addMessage(exerciseID, role, text) {
    if (!conversations.has(exerciseID)) {
        conversations.set(exerciseID, []);
    }

    conversations.get(exerciseID).push({
        role,
        text
    });

    renderConversation();
}

function renderConversation() {
    const container = document.getElementById("tutor-messages");

    container.replaceChildren();

    const messages =
        conversations.get(currentExercise.id) || [];

    for (const message of messages) {
        const item = document.createElement("div");

        item.className =
            message.role === "user"
                ? "message-user"
                : message.role === "error"
                    ? "message-error"
                    : "message-tutor";

        item.textContent = message.text;

        container.appendChild(item);
    }

    container.scrollTop = container.scrollHeight;
}

function setTutorBusy(busy) {
    tutorBusy = busy;

    document.getElementById("ask-btn").disabled =
        busy || endingLab;

    document.getElementById("hint-btn").disabled =
        busy || endingLab;

    document.getElementById("tutor-status").textContent =
        busy ? "Tutor is thinking..." : "";
}

// --------------------
// Ask AI Tutor
// --------------------

async function askTutor(event) {
    event.preventDefault();

    if (!currentExercise || tutorBusy || endingLab) {
        return;
    }

    const input = document.getElementById("tutor-question");
    const question = input.value.trim();

    if (!question) {
        return;
    }

    const exerciseID = currentExercise.id;

    addMessage(exerciseID, "user", question);

    input.value = "";

    setTutorBusy(true);

    try {
        const data = await requestJSON(
            exerciseEndpoint(exerciseID, "tutor"),
            {
                method: "POST",
                headers: {
                    "Content-Type": "application/json"
                },
                body: JSON.stringify({ question })
            }
        );

        addMessage(exerciseID, "tutor", data.answer);

    } catch (error) {
        addMessage(exerciseID, "error", error.message);

    } finally {
        setTutorBusy(false);
    }
}

// --------------------
// Get personalized hint
// --------------------

async function getHint() {
    if (!currentExercise || tutorBusy || endingLab) {
        return;
    }

    const exerciseID = currentExercise.id;

    addMessage(exerciseID, "user", "Give me a hint");

    const used = hintsUsed.get(exerciseID) || 0;
    if (currentExercise.answer_file && used < currentExercise.hints?.length) {
        addMessage(exerciseID, "tutor", currentExercise.hints[used]);
        hintsUsed.set(exerciseID, used + 1);
        return;
    }

    setTutorBusy(true);

    try {
        const data = await requestJSON(
            exerciseEndpoint(exerciseID, "hint"),
            {
                method: "POST"
            }
        );

        addMessage(exerciseID, "tutor", data.hint);

    } catch (error) {
        addMessage(exerciseID, "error", error.message);

    } finally {
        setTutorBusy(false);
    }
}

// --------------------
// End Lab
// --------------------

async function endLab() {
    if (!session || endingLab) {
        return;
    }

    const confirmed = window.confirm(
        "End this lab?\n\n" +
        "Your learning environment, files and saved " +
        "progress will be permanently deleted."
    );

    if (!confirmed) {
        return;
    }

    endingLab = true;

    const button = document.getElementById("end-lab-btn");

    button.disabled = true;
    button.textContent = "Ending Lab...";

    document.getElementById("validate-btn").disabled = true;
    document.getElementById("ask-btn").disabled = true;
    document.getElementById("hint-btn").disabled = true;

    try {
        const response = await fetch(
            `/api/labs/${encodeURIComponent(sessionID)}`,
            {
                method: "DELETE"
            }
        );

        if (!response.ok) {
            throw new Error(await response.text());
        }

        window.location.href = "/";

    } catch (error) {
        window.alert(error.message);

        endingLab = false;

        button.disabled = false;
        button.textContent = "End Lab";

        document.getElementById("validate-btn").disabled =
            validationBusy;

        setTutorBusy(tutorBusy);
    }
}

// --------------------
// Event listeners
// --------------------

document.getElementById("validate-btn")
    .addEventListener("click", validateExercise);

document.getElementById("tutor-form")
    .addEventListener("submit", askTutor);

document.getElementById("hint-btn")
    .addEventListener("click", getHint);

document.getElementById("end-lab-btn")
    .addEventListener("click", endLab);

loadLab();