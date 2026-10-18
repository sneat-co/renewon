package renewon

import (
	"context"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
)

type customReadTransaction struct {
	dal.ReadTransaction
	mockGet func(ctx context.Context, record record.Record) error
}

func (t customReadTransaction) Get(ctx context.Context, record record.Record) error {
	if t.mockGet != nil {
		return t.mockGet(ctx, record)
	}
	return t.ReadTransaction.Get(ctx, record)
}

type customReadwriteTransaction struct {
	dal.ReadwriteTransaction
	mockSet    func(ctx context.Context, record record.Record) error
	mockDelete func(ctx context.Context, key *record.Key) error
}

func (t customReadwriteTransaction) Set(ctx context.Context, record record.Record) error {
	if t.mockSet != nil {
		return t.mockSet(ctx, record)
	}
	return t.ReadwriteTransaction.Set(ctx, record)
}

func (t customReadwriteTransaction) Delete(ctx context.Context, key *record.Key) error {
	if t.mockDelete != nil {
		return t.mockDelete(ctx, key)
	}
	return t.ReadwriteTransaction.Delete(ctx, key)
}

type customDB struct {
	dal.DB
	mockReadonlyTx  func(ctx context.Context, f dal.ROTxWorker, options ...dal.TransactionOption) error
	mockReadwriteTx func(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error
}

func (db customDB) RunReadonlyTransaction(ctx context.Context, f dal.ROTxWorker, options ...dal.TransactionOption) error {
	if db.mockReadonlyTx != nil {
		return db.mockReadonlyTx(ctx, f, options...)
	}
	return db.DB.RunReadonlyTransaction(ctx, f, options...)
}

func (db customDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	if db.mockReadwriteTx != nil {
		return db.mockReadwriteTx(ctx, f, options...)
	}
	return db.DB.RunReadwriteTransaction(ctx, f, options...)
}
