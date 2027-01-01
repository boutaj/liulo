# Líu Lo web

React and Tailwind CSS. Start the Go server, then:

```
npm install
npm run dev
```

Open http://localhost:5173

## Where to find things

| File | What it does |
| --- | --- |
| `src/App.jsx` | Decides which page is shown |
| `src/pages/` | One file per page |
| `src/components/` | Parts that pages are built from |
| `src/api/endpoints.js` | Every backend route. Start here when the backend changes |
| `src/api/client.js` | Sends requests and refreshes the login token |
| `src/api/session.js` | Remembers who is logged in |
| `src/format.js` | How names and times are shown |
| `src/index.css` | The colours |
