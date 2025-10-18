package data

import (
	"fmt"
	"net/url"
	"os"

	"github.com/pocketbase/dbx"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

type Namespace struct {
	ID   string
	Name string
}

func (n *Namespace) FromRecord(record *core.Record, expanded bool) {
	*n = Namespace{
		ID:   record.Id,
		Name: record.GetString("name"),
	}
}

func GetNamespaces(client *pocketbase.PocketBase, user string) ([]Namespace, error) {
	namespaces, err := client.FindRecordsByFilter(
		"namespaces",
		"owner = {:owner}",
		"-created",
		10,
		0,
		dbx.Params{"owner": user},
	)
	if err != nil {
		return nil, err
	}

	entries := make([]Namespace, len(namespaces))
	for i, record := range namespaces {
		entry := Namespace{}
		entry.FromRecord(record, true)
		entries[i] = entry
	}
	return entries, nil
}

type ShortEntry struct {
	ID        string
	Key       string
	Original  *url.URL
	Namespace *Namespace
}

func (e *ShortEntry) FromRecord(record *core.Record, expanded bool) {
	var namespace *Namespace
	if expanded {
		ns := record.ExpandedOne("namespace")
		namespace = &Namespace{
			ID:   ns.Id,
			Name: ns.GetString("name"),
		}
	}
	original, _ := url.Parse(record.GetString("original"))
	*e = ShortEntry{
		ID:        record.Id,
		Original:  original,
		Namespace: namespace,
		Key:       record.GetString("key"),
	}
}

func (e ShortEntry) ShortURL() string {
	return fmt.Sprintf("%s/s/%s/%s", os.Getenv("APP_URL"), e.Namespace.Name, e.Key)
}

func GetShortEntries(client *pocketbase.PocketBase, user string) ([]ShortEntry, error) {
	namespaces, err := client.FindRecordsByFilter(
		"namespaces",
		"owner = {:owner}",
		"-created",
		10,
		0,
		dbx.Params{"owner": user},
	)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(namespaces))
	for i, namespace := range namespaces {
		ids[i] = namespace.Id
	}

	urls, err := client.FindRecordsByFilter(
		"urls",
		"{:namespaces} ~ namespace",
		"-created",
		10,
		0,
		dbx.Params{"namespaces": ids},
	)
	if err != nil {
		return nil, err
	}

	errs := client.ExpandRecords(urls, []string{"namespace"}, nil)
	if len(errs) > 0 {
		return nil, err
	}

	entries := make([]ShortEntry, len(urls))
	for i, record := range urls {
		entry := ShortEntry{}
		entry.FromRecord(record, true)
		entries[i] = entry
	}
	return entries, nil
}

func GetEntry(client *pocketbase.PocketBase, key string) (*ShortEntry, error) {
	records, err := client.FindRecordsByFilter(
		"urls",
		"key = {:key}",
		"-created",
		1,
		0,
		dbx.Params{"key": key},
	)
	if err != nil {
		return nil, err
	}

	entry := &ShortEntry{}
	entry.FromRecord(records[0], false)
	return entry, nil
}
