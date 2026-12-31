# OCI MySQL HeatWave

[OCI MySQL HeatWave upstream](https://docs.oracle.com/en-us/iaas/mysql-database/doc/overview-db-system.html) · [Guide index](README.md)

Persists reports, incident episodes and investigation attempts outside K3s.

## Why a retry can be safe

The Go worker uses ordinary MySQL transactions against the private DB endpoint. InnoDB maintains a clustered primary index and secondary indexes. A unique index on `hour_start` lets MySQL arbitrate concurrent writes for one hour. An upsert can update the existing report while preserving its ID.

For incidents, a generated column exposes the fingerprint only while the incident is open. A unique index rejects a second open row with the same key. Resolved rows evaluate to NULL, so later episodes can reuse the key.

**Failure exercise.** Suppose the database commits a report, then the network drops before the worker receives confirmation. Read by UTC hour and retry with the same key. A new random key would permit duplicates. A unique key protects row identity but cannot prevent a stale retry from overwriting richer evidence.

InnoDB uses [redo logging](https://dev.mysql.com/doc/refman/8.4/en/innodb-redo-log.html) for crash recovery. That log belongs to MySQL. It cannot replay an external AI call. Keep calls outside transactions and track their outcomes separately.

See the [database design](../database/devops-agent.md) for grants and keys. The dashboard has SELECT access only. No HeatWave analytics acceleration is required for these queries.
