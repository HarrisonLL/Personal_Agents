// Package storage persists incidents, investigations and reports in MySQL.
package storage

// Store uses the database permissions of the calling service.
// TODO: Load the latest episode per key, including resolved episodes,
// and persist transitions atomically so overlapping polls are safe to replay.
type Store struct{}
