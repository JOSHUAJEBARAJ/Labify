# Labify

Turn a technical article into **three exercises you can solve in a browser terminal**. Paste a URL and Labify prepares a Linux workspace with the tools, sample data, and starter files needed to practice what you just read.

## Watch the demo

**[Watch Labify turn the jq tutorial into a hands-on lab on Vimeo](https://vimeo.com/1258666075?share=copy&fl=sv&fe=ci)** · 1 min 24 sec

The challenge asks for the author of every Git commit. The first attempt returns just one name. Watch the learner ask the AI Tutor for a hint, fix the filter, and pass the check with all ten names in order.

## Try a lab

The hosted app is private. To follow along, sign in to the controller Sprite, then use your Labify credentials. You can also [run your own instance](#run-labify).

Paste the [jq tutorial](https://jqlang.org/tutorial/) into **Article URL** and select **Generate Lab**. Labify opens the workspace when it’s ready. Each of the three exercises follows the same sequence on one page.

| Part | What you do |
| --- | --- |
| **Concept** | Read a short explanation of the idea and why it matters. |
| **Hands-on instructions** | Run the example commands in the terminal and compare the output with the observations. |
| **Challenge** | Apply the idea to a new problem, save your work in the named answer file, and select **Check Answer**. |

**Check Answer** runs the exercise’s checker against your saved work. Only the challenge earns credit for that exercise. If you get stuck, **Get Hint** reveals two clues in order. You can also ask the AI Tutor to explain your latest result.

## Architecture

The Go server runs on a controller Sprite. It serves the embedded web app, calls Firecrawl and OpenRouter through Fly.io Sprites Connectors, and creates a separate learning Sprite for each lab. The learner’s terminal and the answer checker share the same workspace.

```mermaid
flowchart TB
    Browser["Browser · article URL, terminal, tutor"]
    subgraph Controller["Controller Sprite"]
        API["Go server · authenticated HTTP API"]
        Worker["Background lab creation"]
        Tutor["AI tutor"]
        Check["Answer checker"]
        DB[("SQLite · sessions and progress")]
        API -->|Start job| Worker
        API -->|Question or hint| Tutor
        API -->|Check Answer| Check
        Worker -->|Save lab| DB
        Check -->|Save result| DB
        API -->|Resume lab| DB
    end
    Browser -->|Submit URL and poll progress| API
    Worker -->|Scrape article| Firecrawl["Firecrawl connector"]
    Worker -->|Generate exercises| OpenRouter["OpenRouter connector"]
    Tutor -->|Explain feedback| OpenRouter
    subgraph Learner["Learning Sprite · one per lab"]
        Shell["Interactive Bash shell"]
        Runner["Validation commands"]
        Files["Practice files and learner submissions"]
        Shell -->|Read and write| Files
        Runner -->|Read submission| Files
    end
    API <-->|WebSocket terminal| Shell
    Worker -->|Create Sprite and install packages| Learner
    Worker -->|Write starter files| Files
    Worker -->|Check starter state| Runner
    Check -->|Run and capture output| Runner
    Check -->|Latest result for hints| Tutor
```

### From article to workspace

1. **Start the job.** The browser sends `POST /api/labs` with `Prefer: respond-async`. The server returns `202 Accepted`. The browser polls `GET /api/lab-creation` every three seconds, so a slow model call can continue across a page refresh.
2. **Generate the exercises.** Firecrawl extracts Markdown. The model turns it into a JSON specification with concepts, practice commands, challenges, hints, packages, starter files, and checks. Labify validates the specification and parses each JSON starter file before provisioning.
3. **Prepare the Sprite.** Labify installs the requested packages, blocks outbound internet access, and writes the starter files to `/home/sprite/labify-workspace`. It rejects a lab if a checker already passes on the starter workspace or creates a submission file.
4. **Grade the submission.** Labify checks for a nonempty answer file, runs the exercise’s validation command in the learner’s Sprite, and compares standard output with the expected result. A passing check requires a successful exit and matching, nonempty expected output. The tutor can use the latest result to explain a mismatch.

In-progress jobs live in server memory. Restarting the controller interrupts unfinished generation. Completed sessions and progress live in SQLite, while the learner’s files live on their Sprite.

## Run Labify

Use Go 1.26 and a controller Sprite with access to Firecrawl and OpenRouter. Configure both connectors for the controller and use the full URLs shown in their API usage examples. Labify sends JSON directly to each endpoint. The connector supplies the provider credentials. [Fly.io connector setup](https://fly.io/sprites/ecosystem/)

### Configure the controller

Copy the example file on the controller and fill in the values below.

```sh
cp .env.example .env
```

| Variable | What to set |
| --- | --- |
| `FIRECRAWL_URL` | Full Firecrawl scrape endpoint through the connector, including the scrape path. |
| `OPENROUTER_URL` | Full OpenRouter chat completions endpoint through the connector, including the chat completions path. |
| `SPRITES_TOKEN` | Credential for creating and deleting learning Sprites, configuring their network policies, writing files, and running commands. |
| `LABIFY_USERS` | JSON object mapping usernames to passwords. Use at least 16 characters per password. For a shell file, wrap the JSON in single quotes, e.g. `LABIFY_USERS='{"learner":"replace-with-a-long-unique-password"}'`. |
| `LLM_MODEL` | Optional OpenRouter model ID. Defaults to `openrouter/free`. |
| `LABIFY_DB_PATH` | Optional SQLite database path. Defaults to `$HOME/labify/labify.db`. Use a persistent directory on the controller. |

### Start the server

From the repository root, export the settings and run the server. Go embeds the browser assets into the executable.

```sh
set -a
. ./.env
set +a
go run ./cmd/server
```

The server listens on **`127.0.0.1:8080`**. The current entry point hardcodes that address even though `.env.example` includes `PORT`. Route the controller’s HTTP service to port 8080 with WebSocket support. Open the controller’s HTTPS URL and sign in with a configured user.

To check the running server from a second terminal on the controller, run the following command and enter your password when prompted.

```sh
curl -u learner http://127.0.0.1:8080/healthz
```

## Session lifecycle

- Each user can have one active lab. The controller allows five active labs in total and provisions one lab at a time.
- Refresh the home page to reconnect to a running generation or reopen a saved lab. Use **Full screen** to expand the terminal and **Esc** to return.
- **End Lab** deletes the learning Sprite, its files, and the saved session. The cleanup worker checks for labs older than 24 hours on startup and every five minutes.
