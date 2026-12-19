---
format: https://specscore.org/features-index-specification
---

# Features

This directory tracks the SpecScore feature specifications for the **dalgo2sqlite** repository.

## Index

| Feature | Status | Description |
|---|---|---|
| [dbschema + ddl + ConcurrencyAware Coverage for SQLite](dbschema-ddl-coverage/README.md) | Implemented | `dalgo2sqlite` is a new dal-go driver dedicated to SQLite. It composes [`dalgo2sql`](https://github.com/dal-go/dalgo2sql) for the `dal.DB` read/write surface (`InsertMulti`, `Get`, `Set`, `Delete`, transactions, recordset reader) and adds **SQLite-native implementations** of the three schema-modification capabilities shipped in `dal-go/dalgo`: |

## Open Questions

None at this time.

---
*This document follows the https://specscore.org/features-index-specification*
