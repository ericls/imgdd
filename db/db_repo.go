package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-jet/jet/v2/qrm"
)

type DBRepo interface {
	GetDB() qrm.DB
	GetConn() *sql.DB
	GetIsInTransaction() bool
	WithTransaction(tx *sql.Tx) DBRepo
}

// ErrCommitFailed wraps the error of a failed commit. Unlike an error from
// the transaction's work, after which it is rolled back, the transaction
// may have committed after all, for example when the connection was lost
// after the commit was sent. Undoing side effects outside the database is
// not safe then.
var ErrCommitFailed = errors.New("commit failed")

// RunInTransaction runs fn in a transaction, or in the caller's when repo is
// already in one. A failed commit is wrapped in ErrCommitFailed.
func RunInTransaction[Ret any, Repo DBRepo](repo Repo, fn func(txRepo Repo) (Ret, error)) (Ret, error) {
	// TODO: Implement savepoints
	if repo.GetIsInTransaction() {
		return fn(repo)
	}
	tx, err := repo.GetConn().Begin()
	var empty Ret
	if err != nil {
		return empty, err
	}
	txRepo := repo.WithTransaction(tx)
	ret, err := fn(txRepo.(Repo))
	if err != nil {
		tx.Rollback()
		return empty, err
	}
	err = tx.Commit()
	if err != nil {
		return ret, fmt.Errorf("%w: %w", ErrCommitFailed, err)
	}
	return ret, nil
}

type RepoConn struct {
	DB              qrm.DB
	Conn            *sql.DB
	isInTransaction bool
}

func NewRepoConn(conn *sql.DB) RepoConn {
	return RepoConn{
		DB:              conn,
		Conn:            conn,
		isInTransaction: false,
	}
}

// Implmenting the DBRepo interface
func (repo *RepoConn) GetDB() qrm.DB {
	return repo.DB
}

func (repo *RepoConn) GetConn() *sql.DB {
	return repo.Conn
}

func (repo *RepoConn) GetIsInTransaction() bool {
	return repo.isInTransaction
}

func (repo *RepoConn) WithTransaction(tx *sql.Tx) RepoConn {
	return RepoConn{
		DB:              tx,
		Conn:            repo.Conn,
		isInTransaction: true,
	}
}
