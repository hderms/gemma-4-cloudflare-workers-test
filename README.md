# Streaming response test for Golang Cloudflare Workers + Cloudflare AI
Cloudflare worker in Golang that compiles to WASM and hits cloudflare AI endpoint with streaming responses. Returns Server-Side-Events chunk by chunk to the frontend which can be tested with `bun test.ts --url http://localhost:8787`

# Running
`npm run dev`
