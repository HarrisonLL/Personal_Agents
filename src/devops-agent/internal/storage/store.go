// Package storage persists incidents, investigations and reports in MySQL.
package storage

// Store uses the database permissions of the calling service.
//
// TODO:
//   - Connect to MySQL with verified TLS and service-specific credentials.
//   - Load the latest episode for each key, including resolved episodes.
//   - Persist transitions atomically so replaying observations is safe.
//   - Store investigation results and requested daily reports with duplicate protection.
type Store struct{}
