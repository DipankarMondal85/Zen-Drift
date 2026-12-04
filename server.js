// Local entry point. api/index.js only exports the Express app because Vercel
// runs it as a serverless function, so nothing opens a port on its own.
import app from './api/index.js';

const port = process.env.PORT || 3000;

app.listen(port, () => {
  console.log(`Zen Drift listening on http://localhost:${port}`);
});
