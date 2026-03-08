package services

import (
	"context"
	"github.com/sumedh210/URL-Shortner/internal/database"
	"github.com/sumedh210/URL-Shortner/internal/models"
)

type ShortnerService struct{
	store *database.Postgres
}

func (s *ShortnerService) GetURL(ctx context.Context, shortCode string ) (*models.URL, error ){
	url, err := s.store.GetByShortCode(ctx, shortCode)

	if err!= nil{
		return nil, err
	}

	if url == nil{
		return nil,nil
	}
	return url, nil
}
