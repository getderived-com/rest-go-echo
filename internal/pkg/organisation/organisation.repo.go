package organisation

import (
	"backend/internal/db"
	"backend/internal/gen/dbstore"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type (
	OrganisationRepo interface {
		CreateOrganisation(ctx context.Context, tx pgx.Tx, org *dbstore.CreateOrganisationParams) (dbstore.Organisation, error)
		GetOrgByName(ctx context.Context, name string) (dbstore.Organisation, error)
	}

	DbOrganisationRepo struct {
		q *dbstore.Queries
	}
)

func NewOrganisationRepo() *DbOrganisationRepo {
	return &DbOrganisationRepo{q: db.GetDBQuery()}
}

func (r *DbOrganisationRepo) CreateOrganisation(ctx context.Context, tx pgx.Tx, org *dbstore.CreateOrganisationParams) (dbstore.Organisation, error) {
	q := r.q
	if tx != nil {
		q = r.q.WithTx(tx)
	}
	return q.CreateOrganisation(ctx, *org)
}

func (r *DbOrganisationRepo) GetOrgByName(ctx context.Context, name string) (dbstore.Organisation, error) {
	fmt.Println("Getting org by name", name)
	return r.q.GetOrganisationByName(ctx, name)
}

// ADD REPO HERE
