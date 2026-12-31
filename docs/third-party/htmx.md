# HTMX

[HTMX upstream](https://htmx.org/docs/) · [Guide index](README.md)

Updates part of a server-rendered report page using an HTTP response.

## Clicking a report

An attribute tells HTMX which browser event to listen for. On a button click it requests a URL, parses the HTML response and replaces the chosen region. The Go handler authenticates the request, checks access and reads MySQL. The browser never handles database credentials.

```html
<button hx-get="/reports/42" hx-target="#detail" hx-swap="innerHTML">
  Read report 42
</button>
<section id="detail" aria-live="polite"></section>
```

This illustrates a proposed route. The response should contain just the report fragment. Keep scripts and HTMX attributes in application-owned templates. Sanitize rendered Markdown and prevent untrusted content from supplying active attributes or scripts.

**Try it once implemented.** In browser developer tools, inspect the request's `HX-Request` header and the HTML response. The surrounding page should stay in place. A client-supplied header must never grant access.
