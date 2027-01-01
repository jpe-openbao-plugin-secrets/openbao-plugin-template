# Provider permissions

The engine needs a management key for three provider calls:

- GET /self to check a key before storing it. The answer holds the key's id and whether it may manage keys.
- POST /keys to issue a key, and to make the next management key when the current one is rotated.
- DELETE /keys/{id} to revoke a key, and to delete the old management key after a rotation.

The example provider is invented: these three calls are its whole API, and `secrets/example/standin_test.go` serves them.

A real plugin names here the smallest grant that covers its calls, with a link to the provider's page that says so, and
what is not verified.
