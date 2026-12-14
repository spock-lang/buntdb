package buntdb

import (
	"testing"
)

func TestDeleteAllPreservesIndexChangesAndSetReplaced(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.CreateIndex("idxA", "*", IndexString); err != nil {
		t.Fatal(err)
	}

	t.Run("second_deleteall_preserves_index_changes", func(t *testing.T) {
		err := db.Update(func(tx *Tx) error {
			if err := tx.DeleteAll(); err != nil {
				return err
			}
			if err := tx.CreateIndex("idxB", "*", IndexInt); err != nil {
				return err
			}
			if err := tx.DropIndex("idxA"); err != nil {
				return err
			}
			// A second DeleteAll in the same tx must recreate the CURRENT live indexes
			// (idxB), NOT resurrect dropped idxA and lose created idxB from rbidxs!
			if err := tx.DeleteAll(); err != nil {
				return err
			}
			idxs, err := tx.Indexes()
			if err != nil {
				return err
			}
			if len(idxs) != 1 || idxs[0] != "idxB" {
				t.Fatalf("indexes after second DeleteAll = %v, want [idxB]", idxs)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("set_after_deleteall_returns_previous_and_replaced", func(t *testing.T) {
		err := db.Update(func(tx *Tx) error {
			if err := tx.DeleteAll(); err != nil {
				return err
			}
			if prev, replaced, err := tx.Set("k", "v1", nil); err != nil || prev != "" || replaced {
				t.Fatalf("first Set = (%q, %v, %v), want (\"\", false, nil)", prev, replaced, err)
			}
			prev, replaced, err := tx.Set("k", "v2", nil)
			if err != nil {
				return err
			}
			if prev != "v1" || !replaced {
				t.Fatalf("second Set after DeleteAll = (%q, %v), want (\"v1\", true)", prev, replaced)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}
