# API

These paths are relative to the engine mount. Example answers use made-up values.

## config

Methods: GET, PUT or POST, DELETE.

Fields: address and management_key are required for writes; ca_cert is optional. Every write replaces all three.
The address is an `https://` URL without user, query, fragment, percent sign or dot segment; a slash at its end is dropped. Ca_cert holds PEM
certificates and nothing else. Reads return address, ca_cert and fingerprint, never the key.

Example command:

~~~sh
bao write example/config address=https://provider.example management_key=example-management-key
~~~

Example answer of a read:

~~~json
{"address":"https://provider.example","ca_cert":"","fingerprint":"0123456789ab"}
~~~

## config/rotate-root

Method: PUT or POST. It takes no fields.

The engine makes a new management key at the provider, stores it, and then deletes the old one. When a step fails, the error
names the id of the management key that is left at the provider. The engine keeps no record of it and does not try again: delete
that key at the provider by hand. The key in `config` keeps working. After a crash there is no error to read: look at the provider
for a key named `openbao-management` beside the one in use.

Example command:

~~~sh
bao write -f example/config/rotate-root
~~~

## roles

Method: LIST.

Fields: after is the name after which the list starts. Limit is the maximum number of names.
All names are returned when limit is not set or is not positive. The response field keys
contains the page of role names.

Example command:

~~~sh
bao list example/roles
~~~

Example answer:

~~~json
{"keys":["agent","batch"]}
~~~

## `roles/<name>`

Methods: GET, PUT or POST, DELETE.

Fields: name is the role path value; scope is required on writes; ttl is an optional
key lifetime in seconds. New roles default to one hour. Writes without ttl keep the stored
lifetime; reads return ttl and scope.

Example command:

~~~sh
bao write example/roles/agent scope=read ttl=600
~~~

Example answer of a read:

~~~json
{"ttl":600,"scope":"read"}
~~~

## `creds/<name>`

Method: GET. This creates a provider key and a lease. The lease is not renewable;
revocation deletes the provider key. The key's expiry at the provider is the end of the lease.

Fields: name is the stored role to issue from. The response contains the issued key.

Example command:

~~~sh
bao read example/creds/agent
~~~

Example answer:

~~~json
{"key":"example-issued-key"}
~~~
