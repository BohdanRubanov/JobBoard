# Job Platform Frontend

Next.js + TypeScript frontend for the job platform.

## Local demo

```sh
npm install
cp .env.example .env.local
npm run dev -- --webpack
```

The default API URL is `http://localhost:8080/api/v1`.

Optional OAuth setup:

```sh
NEXT_PUBLIC_GOOGLE_CLIENT_ID=your-google-oauth-client-id.apps.googleusercontent.com
```

Set the same client ID as `GOOGLE_CLIENT_ID` in the Go API. If it is missing, the Google sign-in button is disabled in development instead of failing at runtime.

Implemented public pages:

- `/companies` and `/companies/[id]` use public company and vacancy APIs.
- `/salaries` uses published vacancy salary ranges.
- `/career-advice` and `/career-advice/[slug]` use local article content.

Profile avatars accept JPG, PNG, and WebP files up to 2MB through the authenticated profile editor.

## Checks

```sh
npm run type-check
npx eslint src --max-warnings 0
npm run build
```

`npm run build` uses the stable webpack builder because the default Turbopack production build was hanging in the local verification environment.
