# Go http redirect
Simple HTTP server to redirect requests according to the below config options.

Options can be set as environment variables or as command line flags (lowercase, e.g. `-targethost`). Boolean options must be `true` or `false` (or `1`/`0`).

| Setting      | Explanation                                                                  |
|--------------|------------------------------------------------------------------------------|
| PORT         | Port to listen on, defaults to 8080 if unset                                 |
| TARGETHOST   | specifies what host to redirect to, if unset will use the requested host     |
| TARGETPATH   | Specifies the path to redirect to, if unset will use the requested path      |
| EXCLUDEQUERY | If set, will ignore query params when redirecting                            |
| HTTPREDIRECT | If set, will redirect to http rather than https                              |
| TEMPREDIRECT | If set, will do a temporary redirect (307) rather than a permanent one (308) |
| LOG_LEVEL    | Lowest log level to output (debug, info, warn, error). debug logs each redirect |
| LOG_FORMAT   | Log output format: text (default) or json                                    |
