package libraries

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"folderstructure/internal/constant/entity"
	"folderstructure/internal/constant/model/db"
	"folderstructure/internal/constant/model/persistencedb"
	"folderstructure/internal/storage"

	"github.com/jackc/pgx/v4"
)

type repository struct {
	persistence persistencedb.PersistenceDB
}

func NewLibrary(persistence persistencedb.PersistenceDB) storage.Library {
	return &repository{persistence: persistence}
}

func parseLibraryID(id string) (int32, error) {
	value, err := strconv.ParseInt(id, 10, 32)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("invalid library ID %q", id)
	}

	return int32(value), nil
}

func mapLibrary(id int32, name, category string) entity.Library {
	return entity.Library{
		ID:         strconv.FormatInt(int64(id), 10),
		Name:       name,
		Category:   category,
		Is_Deleted: false,
	}
}

func (r *repository) Create(ctx context.Context, library *entity.Library) error {
	if library == nil {
		return errors.New("library is required")
	}

	return r.persistence.CreateLibrary(ctx, db.CreateLibraryParams{
		Name:     library.Name,
		Category: library.Category,
	})
}

func (r *repository) GetAll(ctx context.Context) ([]entity.Library, error) {
	rows, err := r.persistence.GetAllLibrary(ctx)
	if err != nil {
		return nil, err
	}

	libraries := make([]entity.Library, 0, len(rows))
	for _, row := range rows {
		libraries = append(libraries, mapLibrary(row.ID, row.Name, row.Category))
	}

	return libraries, nil
}

func (r *repository) GetByID(ctx context.Context, id string) (*entity.Library, error) {
	libraryID, err := parseLibraryID(id)
	if err != nil {
		return nil, err
	}

	row, err := r.persistence.GetLibraryByID(ctx, libraryID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrLibraryNotFound
		}
		return nil, err
	}

	library := mapLibrary(row.ID, row.Name, row.Category)
	return &library, nil
}

func (r *repository) Update(ctx context.Context, library *entity.Library) (*entity.Library, error) {
	if library == nil {
		return nil, errors.New("library is required")
	}

	libraryID, err := parseLibraryID(library.ID)
	if err != nil {
		return nil, err
	}

	row, err := r.persistence.UpdateLibrary(ctx, db.UpdateLibraryParams{
		ID:       libraryID,
		Name:     library.Name,
		Category: library.Category,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, storage.ErrLibraryNotFound
		}
		return nil, err
	}

	updated := mapLibrary(row.ID, row.Name, row.Category)
	return &updated, nil
}

func (r *repository) SoftDelete(ctx context.Context, id string) error {
	libraryID, err := parseLibraryID(id)
	if err != nil {
		return err
	}

	rowsAffected, err := r.persistence.SoftDeleteLibrary(ctx, libraryID)
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return storage.ErrLibraryNotFound
	}
	return nil
}
