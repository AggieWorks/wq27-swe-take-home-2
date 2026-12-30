# AggieWorks · Winter 2027 software engineering assessment

AggieWorks is a student-run software organization at UC Davis. Dibs helps students find deals at local businesses. You’ll join an existing codebase and add **one original feature** that helps someone use Dibs.

## What to build

Choose a small problem you can demonstrate from start to finish. What might help a student compare offers, spot a deal that may be out of date, or plan a lunch within a budget? These are prompts for inspiration. Your own idea is welcome.

A complete submission gives someone a working path through all three layers.

- **Frontend:** A user can discover the feature, take an action and understand the result. Handle at least one relevant empty, invalid or failure case.
- **Backend:** Add or change Go API behavior. Include a meaningful decision, rule, validation or computation beyond passing data through. Preserve other callers.
- **Database:** Use PostgreSQL for real data. A meaningful query over existing tables qualifies. If you need new persistent state, include a new numbered Goose migration and explain how to apply it. Leave existing migrations intact.

Show one successful use and one edge case with automated tests or repeatable manual steps and expected results. Choose a feature that can be reviewed for free. A guest-accessible feature is sufficient. No deployment, new account system, paid API, video or extra feature is required.

## Time recommendation

We recommend spending no more than 5 hours on this take-home assignment. If you run into any blockers or have questions, please reach out to us at aggieworksatucd@gmail.com.

## Start locally

You’ll need Git, Docker with Compose v2, Node.js 22.x and pnpm 10.33.0. Docker supplies PostgreSQL 16, Go and the API, so you only need Go 1.27.x on your computer for separate Go checks. Commands use a POSIX shell on macOS, Linux or WSL2 with Docker integration.

### 1. Get the starter code

Everyone starts from the same commit of the public [AggieWorks starter repository](https://github.com/AggieWorks/wq27-swe-take-home-2). Copy the full commit hash from the [Notion submission guidelines](https://aggieworks.notion.site/W27-Software-Engineer-Non-Accelerate-Project-Submission-Guidelines-63e99f7761e48300a24481560d814029). Use the hash listed there, even if the public repository has newer commits.

Open a terminal in a folder that isn’t already inside a Git repository. Clone the starter into a new folder:

```sh
git clone https://github.com/AggieWorks/wq27-swe-take-home-2.git dibs-w27
cd dibs-w27
```

Check out the starter commit on your local `main` branch. Replace `PASTE_FULL_COMMIT_HASH` with the hash from Notion:

```sh
git switch -C main PASTE_FULL_COMMIT_HASH
```

Git may say your branch is behind `origin/main`. That’s expected, so don’t run `git pull`.

Print your current commit and check that it matches the hash in Notion:

```sh
git rev-parse HEAD
```

Remove the connection to the AggieWorks repository so you can’t push to it by accident, then list what’s left:

```sh
git remote remove origin
git remote -v
```

The last command should print nothing. You now have your own local copy, Git history included. Run the rest of the commands from the `dibs-w27` folder unless a step says otherwise.

Finally, check your tools. You should see Node.js 22 and Docker Compose version 2 or newer:

```sh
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

## Submit your work

The public AggieWorks repository is only where you get the starter code. You’ll submit your work in a **new private repository under your own GitHub account**.

### 1. Commit your work

Add a **My submission** section at the top of this README that covers the [submission checklist](#my-submission-checklist). Then, from the `dibs-w27` folder, review your changes:

```sh
git status --short
git add -A
git diff --cached --stat
git diff --cached
```

Make sure no credentials, local environment files (such as `.env`), uploads or other private files are included. If the diff opens in a scrolling view, press `q` to leave it. Then commit your work and submission notes:

```sh
git commit -m "Submit my Dibs feature"
```

If Git says there is nothing to commit, your work is already committed and you can continue. If it asks who you are, run the commands it suggests to set your name and email, then commit again.

### 2. Create your private repository

On GitHub, [create a new repository](https://github.com/new) under your account:

- Set the visibility to **Private**.
- Leave it empty. Don’t add a README, license or `.gitignore`.
- Don’t fork the AggieWorks repository.

Copy the new repository’s HTTPS URL.

### 3. Connect and push

Add your private repository as the new remote. Replace the example URL with yours:

```sh
git remote add origin https://github.com/YOUR-USERNAME/YOUR-PRIVATE-REPO.git
git remote -v
```

Check that both lines show **your** private repository, not AggieWorks. If you mistyped your URL, run `git remote set-url origin` followed by the correct URL, then check again. If Git says `origin` already exists, don’t push yet. Email us at aggieworksatucd@gmail.com first.

Once the URL is correct, push your work:

```sh
git push -u origin main
```

Git may ask you to sign in. GitHub doesn’t accept your account password here, so use the browser sign-in if offered, [GitHub CLI](https://cli.github.com/) (`gh auth login`) or a personal access token. If the push is rejected because of a missing `workflow` permission, add that permission to your token, or run `gh auth refresh -s workflow` if you use GitHub CLI.

Then get your final commit hash:

```sh
git rev-parse HEAD
```

Copy the whole 40-character hash.

### 4. Invite both reviewers

In your private repository on GitHub, go to **Settings → Collaborators → Add people** and invite **both** reviewers:

- [`kavishkartha05`](https://github.com/kavishkartha05)
- [`suruberry`](https://github.com/suruberry)

Your repository must stay private, and both reviewers need access so we can evaluate your submission. We’ll only read your code.

### 5. Submit your application

In the [AggieWorks application](https://airtable.com/appC96PWvkKcLHzqa/pagGrs0jK6gkozulR/form), submit the following by the posted deadline:

- Your private GitHub repository URL.
- Your full final commit hash.
- Confirmation that your repository is private and both reviewers have been invited.

We use the commit hash to evaluate the exact version of your work that you submitted. Please don’t amend, delete or replace that commit after submitting. Keep it available, along with reviewer access, until recruitment concludes. After that, follow our closing instructions to remove reviewer access and delete your assessment copies.

If you have trouble with any of these steps, email aggieworksatucd@gmail.com before the deadline. Please don’t share your code publicly.

### My submission checklist

- [ ] Explain the user problem, your feature and where to try it.
- [ ] Describe the UI → API → database path, one tradeoff and any new setup or migration.
- [ ] Give test steps, expected and actual results, and checks you could not run.
- [ ] Report time spent, setup interruptions, known limitations and unfinished work.
- [ ] Include AI disclosure and credits. Optional screenshots or a short demo must stay private.

We’ll review your feature, how you approached the problem, and how your changes fit into the existing codebase. Be ready to walk us through your implementation, explain a tradeoff you made, and show how you verified that it works. Keep your scope manageable. A focused, well-executed feature is plenty.
