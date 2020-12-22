## v0.3.2 (December 11, 20202)

### Bug Fixes

* Correctly monitor and wait on background child processes to
  complete that have been initiated by a user’s script
  ([!59](https://gitlab.com/ecp-ci/jacamar-ci/-/merge_requests/59)).
* Use Go’s `net/url` package when identifying target host for broker
  interactions.
