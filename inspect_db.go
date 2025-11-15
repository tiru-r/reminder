package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/dgraph-io/badger/v4"
	"notes-reminder-app/internal/notes"
	"notes-reminder-app/internal/reminders"
)

func main() {
	// Open the database
	opts := badger.DefaultOptions("./data")
	opts.Logger = nil // Suppress badger logs
	db, err := badger.Open(opts)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if len(os.Args) > 1 && os.Args[1] == "keys" {
		listAllKeys(db)
		return
	}

	fmt.Println("=== NOTES ===")
	listNotes(db)
	
	fmt.Println("\n=== REMINDERS ===")
	listReminders(db)
}

func listAllKeys(db *badger.DB) {
	err := db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		opts.PrefetchValues = false
		it := txn.NewIterator(opts)
		defer it.Close()

		fmt.Println("All keys in database:")
		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			key := item.Key()
			fmt.Printf("- %s\n", string(key))
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}

func listNotes(db *badger.DB) {
	err := db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		it := txn.NewIterator(opts)
		defer it.Close()

		prefix := []byte("note:")
		for it.Seek(prefix); it.Valid() && bytes.HasPrefix(it.Item().Key(), prefix); it.Next() {
			item := it.Item()
			key := item.Key()
			
			err := item.Value(func(val []byte) error {
				var note notes.Note
				if err := json.Unmarshal(val, &note); err != nil {
					fmt.Printf("Error unmarshaling note %s: %v\n", string(key), err)
					return nil
				}
				
				fmt.Printf("Key: %s\n", string(key))
				fmt.Printf("  ID: %s\n", note.ID)
				fmt.Printf("  Title: %s\n", note.Title)
				fmt.Printf("  Content: %.50s...\n", note.Content)
				fmt.Printf("  Created: %s\n", note.CreatedAt.Format("2006-01-02 15:04:05"))
				fmt.Printf("  Updated: %s\n", note.UpdatedAt.Format("2006-01-02 15:04:05"))
				fmt.Println()
				return nil
			})
			if err != nil {
				fmt.Printf("Error reading value for %s: %v\n", string(key), err)
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}

func listReminders(db *badger.DB) {
	err := db.View(func(txn *badger.Txn) error {
		opts := badger.DefaultIteratorOptions
		it := txn.NewIterator(opts)
		defer it.Close()

		prefix := []byte("reminder:")
		for it.Seek(prefix); it.Valid() && bytes.HasPrefix(it.Item().Key(), prefix); it.Next() {
			item := it.Item()
			key := item.Key()
			
			err := item.Value(func(val []byte) error {
				var reminder reminders.Reminder
				if err := json.Unmarshal(val, &reminder); err != nil {
					fmt.Printf("Error unmarshaling reminder %s: %v\n", string(key), err)
					return nil
				}
				
				fmt.Printf("Key: %s\n", string(key))
				fmt.Printf("  ID: %s\n", reminder.ID)
				fmt.Printf("  Title: %s\n", reminder.Title)
				fmt.Printf("  Content: %.50s...\n", reminder.Content)
				fmt.Printf("  Due: %s\n", reminder.DueDate.Format("2006-01-02 15:04:05"))
				fmt.Printf("  Completed: %v\n", reminder.Completed)
				fmt.Printf("  Created: %s\n", reminder.CreatedAt.Format("2006-01-02 15:04:05"))
				fmt.Println()
				return nil
			})
			if err != nil {
				fmt.Printf("Error reading value for %s: %v\n", string(key), err)
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
}