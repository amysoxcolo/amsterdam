# Changelog

## Release 0.2.2 - December 4, 2026

### Bug Fixes

* Fixed template rendering panics causing crashes when rendering certain topics in Electric Minds Reborn.
* Fixed a bug with pagination on the System Audit Logs page.

### Enhancements

* Added support for more metadata in pages: description, generator, canonical link.

## Release 0.2.1 - November 14, 2026

### Bug Fixes

* Fixed an issue in selecting log levels.
* Template functions now panic on error for quicker error handling.

### Enhancements

* Added database connection pooling.
* Added timeouts and rate limiting on HTTP requests.
* Updated Echo to version 5, and added a selectable IP resolver which can be configured based on Amsterdam setup.

### Meta-Enhancements

* Release build action updated.

## Release 0.2.0 - April 29, 2026

### Bug Fixes

* Architectural error: conference aliases now have community scope, rather than global scope.
* Fix to link for showing hidden posts.

### Enhancements

* Added database initialization, conversion from Venice, and migration scripts.
* Admin can now change the name of a user account (issue #2).
* Apple site icon added (issue #5).

### Meta-Enhancements

* Action included to automagically build binaries when a release happens.

## Release 0.1.1 - April 11, 2020

* Fixed a bug in post link resolution at post time which was causing the conference alias to be set incorrectly (issue #3).

## Release 0.1.0 - April 6, 2026

* Implemented all functionality from the last known version of the Venice Web Communities System, circa 2006.
