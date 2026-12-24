---
tagline: Transform and master your event-driven API specs with ease.
---

`asyncapi` is a Go package that reads an [AsyncAPI](https://www.asyncapi.com) specification, the file that describes
the messages an application sends and receives, into Go types, checks it, and writes it back.

It is for Go programs that work on such specifications: to check one before it is published, to clean one up, or to
change one in code. What it writes stays easy to compare with what it read, as channels, messages and schemas keep their
order. [asyncapi-codegen](https://github.com/MarkRosemaker/asyncapi-codegen) generates code from the specifications it reads.

It is the counterpart of [openapi](https://github.com/MarkRosemaker/openapi) for event-driven APIs and follows the same design, so both packages can be used side by side.
