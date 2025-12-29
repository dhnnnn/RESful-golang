package helper

import "database/sql"

func CommitOrRollback(tx *sql.Tx) {
	err := recover()

	if err != nil {
		rollbackErr := tx.Rollback()
		PanicIfErr(rollbackErr)
		panic(err)
	} else {
		errCommit := tx.Commit()
		PanicIfErr(errCommit)
	}
}