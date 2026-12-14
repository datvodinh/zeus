// Package vault keeps the values of stored secrets in OpenBao's key-value store, one secret a connector, and moves
// the ones a broker before kept sealed in Postgres there once. Only lease may import it (depguard).
package vault
