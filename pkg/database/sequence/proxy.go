package sequence

import "orion.io/tools/metabox/pkg/market/base/quote"

type safeDatabase struct {
	Database
}

func NewSafeDatabase(database Database) Database {
	if safe, ok := database.(*safeDatabase); ok {
		return safe
	}
	return &safeDatabase{database}
}

func (database *safeDatabase) Count() int {
	database.Locker().RLock()
	defer database.Locker().RUnlock()
	return database.Database.Count()
}

func (database *safeDatabase) Read(key uint64, buffer []byte) (int, error) {
	database.Locker().RLock()
	defer database.Locker().RUnlock()
	return database.Database.Read(key, buffer)
}

func (database *safeDatabase) ReadQuotes(key uint64, quotes []quote.Quote) (int, error) {
	database.Locker().RLock()
	defer database.Locker().RUnlock()
	return database.Database.ReadQuotes(key, quotes)
}

func (database *safeDatabase) Write(data []byte) error {
	database.Locker().Lock()
	defer database.Locker().Unlock()
	return database.Database.Write(data)
}

func (database *safeDatabase) WriteQuotes(quotes []quote.Quote) error {
	database.Locker().Lock()
	defer database.Locker().Unlock()
	return database.Database.WriteQuotes(quotes)
}
