# Roadmap

Work not yet done. An entry is deleted once it is.

## Merging duplicate content

Formatting a specification was to include merging duplicate content, as
[openapi-compress](https://github.com/MarkRosemaker/openapi-compress) does for
OpenAPI.

## Merging traits

The specification says that the traits of an operation and of a message "MUST
be merged" into it, and how. They are read, checked and written back, but
whoever wants the operation or the message with its traits has to merge them.

## References to other documents

A `$ref` to another file or URL, as `./common.json#/schemas/ID`, fails to
load.

## What Validate misses

- A variable in a server's `host` or `pathname`, as `{port}`, that its
  `variables` do not declare.
- An example of a message that its payload's schema would reject, although the
  specification says it "MUST validate".
