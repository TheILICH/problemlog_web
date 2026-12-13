package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Tag struct {
	ID           int64     `db:"id"            json:"id"`
	Name         string    `db:"name"          json:"name"`
	Description  string    `db:"description"   json:"description"`
	ProblemCount int       `db:"problem_count" json:"problem_count"`
	CreatedAt    time.Time `db:"created_at"    json:"created_at"`
}

type NewTag struct {
	Name        string
	Description string
}

type TagPatch struct {
	Name        *string
	Description *string
}

const tagSelect = `
	SELECT t.id, t.name, t.description,
	       (SELECT count(*) FROM problem_tags pt WHERE pt.tag_id = t.id)::int AS problem_count,
	       t.created_at
	FROM tags t`

func (s *Store) ListTags(ctx context.Context) ([]Tag, error) {
	rows, err := s.pool.Query(ctx, tagSelect+" ORDER BY t.name")
	if err != nil {
		return nil, err
	}
	tags, err := pgx.CollectRows(rows, pgx.RowToStructByName[Tag])
	return emptyIfNil(tags), err
}

func (s *Store) GetTag(ctx context.Context, id int64) (Tag, error) {
	return getTag(ctx, s.pool, id)
}

func getTag(ctx context.Context, q dbtx, id int64) (Tag, error) {
	rows, err := q.Query(ctx, tagSelect+" WHERE t.id = $1", id)
	if err != nil {
		return Tag{}, err
	}
	t, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Tag])
	if errors.Is(err, pgx.ErrNoRows) {
		return Tag{}, ErrTagNotFound
	}
	return t, err
}

func (s *Store) CreateTag(ctx context.Context, in NewTag) (Tag, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO tags (name, description) VALUES ($1, $2)
		RETURNING id`, in.Name, in.Description).Scan(&id)
	if isUniqueViolation(err) {
		return Tag{}, ErrTagExists
	}
	if err != nil {
		return Tag{}, err
	}
	return getTag(ctx, s.pool, id)
}

func (s *Store) UpdateTag(ctx context.Context, id int64, patch TagPatch) (Tag, error) {
	var gotID int64
	err := s.pool.QueryRow(ctx, `
		UPDATE tags SET
			name        = COALESCE($2, name),
			description = COALESCE($3, description)
		WHERE id = $1
		RETURNING id`, id, patch.Name, patch.Description).Scan(&gotID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return Tag{}, ErrTagNotFound
	case isUniqueViolation(err):
		return Tag{}, ErrTagExists
	case err != nil:
		return Tag{}, err
	}
	return getTag(ctx, s.pool, id)
}

func (s *Store) DeleteTag(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM tags WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTagNotFound
	}
	return nil
}

func (s *Store) ListTagProblems(ctx context.Context, userID, tagID int64, f ProblemFilter) ([]Problem, error) {
	ok, err := tagExists(ctx, s.pool, tagID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrTagNotFound
	}
	f.TagID = tagID
	return s.ListProblems(ctx, userID, f)
}

func (s *Store) ListProblemTags(ctx context.Context, userID, problemID int64) ([]Tag, error) {
	ok, err := problemExists(ctx, s.pool, userID, problemID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrProblemNotFound
	}
	rows, err := s.pool.Query(ctx, tagSelect+`
		WHERE EXISTS (SELECT 1 FROM problem_tags pt WHERE pt.tag_id = t.id AND pt.problem_id = $1)
		ORDER BY t.name`, problemID)
	if err != nil {
		return nil, err
	}
	tags, err := pgx.CollectRows(rows, pgx.RowToStructByName[Tag])
	return emptyIfNil(tags), err
}

func (s *Store) AttachTag(ctx context.Context, userID, problemID, tagID int64) (Problem, error) {
	var p Problem
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if ok, err := problemExists(ctx, tx, userID, problemID); err != nil || !ok {
			return orNotFound(err, ErrProblemNotFound)
		}
		if ok, err := tagExists(ctx, tx, tagID); err != nil || !ok {
			return orNotFound(err, ErrTagNotFound)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO problem_tags (problem_id, tag_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`, problemID, tagID); err != nil {
			return err
		}
		var err error
		p, err = getProblem(ctx, tx, userID, problemID)
		return err
	})
	return p, err
}

func (s *Store) DetachTag(ctx context.Context, userID, problemID, tagID int64) error {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM problem_tags pt USING problems p
		WHERE pt.problem_id = $1 AND pt.tag_id = $2 AND p.id = pt.problem_id AND p.user_id = $3`,
		problemID, tagID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if ok, err := problemExists(ctx, s.pool, userID, problemID); err != nil || !ok {
		return orNotFound(err, ErrProblemNotFound)
	}
	if ok, err := tagExists(ctx, s.pool, tagID); err != nil || !ok {
		return orNotFound(err, ErrTagNotFound)
	}
	return ErrTagNotAttached
}

func orNotFound(err, notFound error) error {
	if err != nil {
		return err
	}
	return notFound
}
