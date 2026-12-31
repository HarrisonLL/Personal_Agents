# Groq API

[Groq API upstream](https://console.groq.com/docs/openai) · [Guide index](README.md)

Optionally generates an explanation from a bounded set of incident evidence.

## One investigation request

Our Go worker chooses an incident, removes sensitive fields and constructs a prompt. It sends a chat completion request to the provider's OpenAI-compatible endpoint. The provider runs the selected model and returns generated text and usage information. The model has no direct access to our cluster.

The worker stores the returned Markdown once in `investigations.analysis`. Separate confirmed evidence from possible causes. Recommendations are advisory. Healthy reports use Go templates and need no model calls.

**Failure exercise.** A request times out after the provider accepts it. The worker cannot know whether inference completed. Record the failed attempt, finish the factual report and bound any later retry. A retry may consume quota again.

Check [current limits](https://console.groq.com/docs/rate-limits) and [data controls](https://console.groq.com/docs/your-data) before enabling the integration. Keep API keys outside Git. Send only approved fields and leave raw logs, secrets and full Kubernetes objects out of the prompt.
