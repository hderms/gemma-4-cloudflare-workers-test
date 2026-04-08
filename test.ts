import { $ } from "bun";
import { parseArgs } from "util";

const { values, positionals } = parseArgs({
  args: Bun.argv,
  options: {
    url: {
      type: "string",
    }
  },
  strict: true,
  allowPositionals: true,
});

async function consumeSSE(url: string) {
  const response = await fetch(url, {
    headers: { Accept: "text/event-stream" },
    method: "POST",
    body: JSON.stringify({prompt: "what is the air speed velocity of an unladen swallow "})
  });

  if (!response.body) return;

  // Use the ReadableStream API to process the SSE stream
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();

  console.log("Connected to SSE stream...");

  while (true) {
    const { value, done } = await reader.read();
    if (done) break;
    
    console.log(value)
  }
}

console.log(values)
console.log(positionals)
await consumeSSE(values.url);