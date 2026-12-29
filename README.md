# AggieWorks · Winter 2027 software engineering assessment

AggieWorks is a student-run software organization at UC Davis. Dibs helps students find deals at local businesses. You’ll join an existing codebase for five hours and add **one original feature** that helps someone use Dibs.

## What to build

Choose a small problem you can demonstrate from start to finish. What might help a student compare offers, spot a deal that may be out of date, or plan a lunch within a budget? These are prompts for inspiration. Your own idea is welcome.

A complete submission gives someone a working path through all three layers.

- **Frontend** — A user can discover the feature, take an action and understand the result. Handle at least one relevant empty, invalid or failure case.
- **Backend** — Add or change Go API behavior. Include a meaningful decision, rule, validation or computation beyond passing data through. Preserve other callers.
- **Database** — Use PostgreSQL for real data. A meaningful query over existing tables qualifies. If you need new persistent state, include a new numbered Goose migration and explain how to apply it. Leave existing migrations intact.

Show one successful use and one edge case with automated tests or repeatable manual steps and expected results. Choose a feature that can be reviewed for free. A guest-accessible feature is sufficient. No deployment, new account system, paid API, video or extra feature is required.

## Five hours of active work

Get the unchanged starter running first. Downloading tools, installing starter dependencies, seeding the database, confirming the baseline works and arranging private access are outside the clock. Pause for documented starter or environment failures beyond your control. Record the error, time lost and what you tried. Contact recruiting through the application if blocked.

Start the clock when you begin exploring code for your solution or choosing an idea. Count planning, feature-specific setup, implementation, debugging, tests and writing your notes. You can split the time across sessions. Reserve the last 30 minutes for checking and explaining your work. Stop at five hours and submit what works, including partial work. Describe anything unfinished and your next step.

## Start locally

Use the approved starter ZIP linked in your application. Extract it and open a terminal in the folder containing this README and compose.yaml. Commands use a POSIX shell on macOS, Linux or WSL2 with Docker integration. Use Git, Docker with Compose v2, Node.js 22.x and pnpm 10.33.0. Docker supplies PostgreSQL 16, Go and the API. Host Go 1.27.x is only needed for separate Go checks.

### 1. Save a clean starting point

If you cloned the public repository, keep it untouched and start in a separate folder with the authorized ZIP. Transfer only your own edits after checking the starter revision with recruiting. Do not change a clone’s remotes. Use a fresh extracted folder outside any Git repository. Keep the hidden files, including .env.example and .gitignore.

```sh
# If the following command prints a directory, stop and use a fresh folder.
git rev-parse --show-toplevel 2>/dev/null || echo "Fresh folder"
```

If you saw “Fresh folder”, continue.

```sh
git init -b main
git add .
git commit -m "Start from the AggieWorks W27 starter"
node --version
docker compose version
```

### 2. Start the database and API

Use only the sample local configuration and a fresh local database. The API applies migrations automatically. Keep this terminal open.

```sh
cp .env.example .env
printf '%s\n' 'NEXT_PUBLIC_BASE_API_URL=http://localhost:8080' > frontend/.env.local
docker compose config -q
docker compose up --build
```

The root .env supplies POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB, POSTGRES_HOST (db in Compose), POSTGRES_PORT, POSTGRES_SSLMODE, APP_ENV, JWT_SECRET, FRONTEND_URL and API_PUBLIC_URL. Keep the example defaults. The frontend only needs the public API URL above. Keep server secrets out of frontend files. Leave analytics and map keys empty.

### 3. Load sample deals and start the frontend

In another terminal at the root, wait until the first command returns JSON. Then run the rest.

```sh
curl -fsS http://localhost:8080/api/business
sh scripts/seed.sh
curl -fsS 'http://localhost:8080/api/deal?search=Fluffy'
cd frontend
corepack pnpm --version   # expect 10.33.0
corepack pnpm install --frozen-lockfile
corepack pnpm dev
```

If Corepack is unavailable, install pnpm 10.33.0 and substitute pnpm for corepack pnpm throughout. Use the checked-in pnpm lockfile. The seed script sends SQL to psql inside the database container through Compose and skips existing fixture IDs. A fresh setup has 16 businesses and 10 deals.

Open [Dibs locally](http://localhost:3000). Search for Fluffy, open a deal, then try a search with no matches. Keep both servers local. To stop, press Ctrl+C in the frontend terminal and run `docker compose stop` from the root. Use `docker compose up` and restart the frontend to resume.

### Optional sign-in

Browsing and search work as a guest. Posting, likes, profile edits and uploads require the existing Google session. If you choose one of these paths, use a personal development OAuth web client with your account as a test user. Register the exact redirect URI `http://localhost:8080/api/auth/google/callback`. Set GAUTH_CLIENT_ID, GAUTH_CLIENT_SECRET and GAUTH_CLIENT_CALLBACK_URL in the root .env, then run `docker compose up -d --force-recreate backend`. Use localhost consistently. Never share credentials. Give reviewers a way to check your logic without your account.

### Where to look and what to check

- Follow the feed from frontend/src/app/page.tsx through frontend/src/actions/deals.ts to backend/internal/adapter/http/router.go. Business logic lives in backend/internal/core/service. Queries, migrations and seed data live in backend/internal/adapter/store/postgres.
- On Windows, run all commands inside WSL2 with Unix line endings. On Linux, ensure your account can run Docker Compose. In frontend, run `corepack pnpm test`, `corepack pnpm lint:check` (includes type checking) and `corepack pnpm build` with the dev server stopped. In backend, `go test ./...` requires host Go and Docker. Record which checks you actually ran.
- If ports 3000, 5432 or 8080 are busy, stop the conflicting local service. Check `docker compose ps` and `docker compose logs backend db`. For an empty feed, confirm the API responds and rerun the seed command. For a new migration, restart the backend with `docker compose up -d --build backend` and check migration logs. Keep unrelated databases disconnected. Never delete volumes to troubleshoot.
- If the API URL is missing, check frontend/.env.local and restart the frontend. If sign-in fails, check the callback, use one browser tab and start sign-in again. Choose a guest path if you prefer.

## Independent work, AI and outside resources

Work individually. You may consult documentation, open-source libraries and AI tools for explanations, debugging or bounded suggestions. Keep starter code, solution files, credentials and personal data out of external prompts and cloud indexing. Use generic examples. Do not ask another person or an agent to complete the assignment, copy another submission or build a feature centered on an AI wrapper.

Credit borrowed code and resources. State which AI tools you used, for what, and how you checked their output, or write “No AI used.” You should be able to trace your implementation and explain a tradeoff without AI in an interview.

## Submit privately

1. Add a **My submission** section at the top of this README. Include the checklist below.
2. On GitHub create a **new, empty private repository** under your account. Leave README, license and .gitignore initialization off. Do not fork or publish. Copy its HTTPS URL.
3. From the project root, review the staged files and confirm no .env files with secrets, uploads or credentials are included. Substitute your own private URL below. Verify the destination before pushing.

```sh
git status --short
git add -A
git diff --cached --stat
git diff --cached
git commit -m "Submit my Dibs feature"
git remote add origin https://github.com/YOUR-USERNAME/YOUR-PRIVATE-REPO.git
git remote -v
git push -u origin main
git rev-parse HEAD
```

If you already committed all changes, skip the extra commit. If origin already exists, stop and verify it with recruiting. Confirm the URL and private visibility before running the push line. Never push to AggieWorks.

4. In Settings → Collaborators → Add people, invite only the GitHub usernames listed in the application. Personal repository collaborators can write to the repository. Reviewers will only read it. If the usernames are missing, contact recruiting before inviting anyone.
5. Submit the private repository URL and final commit hash in the application by its stated deadline. Do not replace that commit or amend it during invitation corrections. If GitHub access is unavailable, send recruiting the hash before the deadline and request the approved restricted submission channel. Do not post files publicly. Recruiting will confirm access or contact you for an invitation correction. Keep everything private until recruiting closes, then remove access and delete your assessment copies as directed in the closing notice.

### My submission checklist

- [ ] Explain the user problem, your feature and where to try it.
- [ ] Describe the UI → API → database path, one tradeoff and any new setup or migration.
- [ ] Give test steps, expected and actual results, and checks you could not run.
- [ ] Report time spent, setup interruptions, known limitations and unfinished work.
- [ ] Include AI disclosure and credits. Optional screenshots or a short demo must stay private.

We’ll review your feature, how you approached the problem, and how your changes fit into the existing codebase. Be ready to walk us through your implementation, explain a tradeoff you made, and show how you verified that it works. Keep your scope manageable within the five-hour limit. A focused, well-executed feature is plenty.
