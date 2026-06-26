package like

import (
	"blok/internal/domain"
	"blok/pkg/cache"
	"blok/pkg/connection"
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type CountService struct {
	redis *cache.RedisClient
	db    connection.DB
}

func NewCountService(redis *cache.RedisClient, db connection.DB) *CountService {
	return &CountService{
		redis: redis,
		db:    db,
	}
}

// GetVideoLikes - Redis-den like sanyny al
func (s *CountService) GetVideoLikes(ctx context.Context, videoID domain.VideoID) (int, error) {
	key := fmt.Sprintf("video:likes:%s", videoID.String())

	count, err := s.redis.Client.Get(ctx, key).Int()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return count, nil
}

// IncrementVideoLike - like goşulanda +1
func (s *CountService) IncrementVideoLike(ctx context.Context, videoID domain.VideoID) error {
	key := fmt.Sprintf("video:likes:%s", videoID.String())

	if err := s.redis.Client.Incr(ctx, key).Err(); err != nil {
		return err
	}

	s.redis.Client.Expire(ctx, key, 30*24*time.Hour)
	return nil
}

// DecrementVideoLike - like aýyrylanda -1
func (s *CountService) DecrementVideoLike(ctx context.Context, videoID domain.VideoID) error {
	key := fmt.Sprintf("video:likes:%s", videoID.String())
	return s.redis.Client.Decr(ctx, key).Err()
}

// GetMultipleVideosLikes - köp video like sany (batch)
func (s *CountService) GetMultipleVideosLikes(ctx context.Context, videoIDs []domain.VideoID) (map[string]int, error) {
	if len(videoIDs) == 0 {
		return map[string]int{}, nil
	}

	pipe := s.redis.Client.Pipeline()
	keys := make([]string, len(videoIDs))

	for i, id := range videoIDs {
		keys[i] = fmt.Sprintf("video:likes:%s", id.String())
		pipe.Get(ctx, keys[i])
	}

	cmds, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	result := make(map[string]int)
	for i, cmd := range cmds {
		if cmd.Err() == nil {
			if val, ok := cmd.(*redis.StringCmd); ok {
				intVal, _ := val.Int()
				result[videoIDs[i].String()] = intVal
			}
		}
	}
	return result, nil
}

// Photo üçin like count
func (s *CountService) GetPhotoLikes(ctx context.Context, photoID domain.PhotoID) (int, error) {
	key := fmt.Sprintf("photo:likes:%s", photoID.String())
	count, err := s.redis.Client.Get(ctx, key).Int()
	if err == redis.Nil {
		return 0, nil
	}
	return count, err
}

func (s *CountService) IncrementPhotoLike(ctx context.Context, photoID domain.PhotoID) error {
	key := fmt.Sprintf("photo:likes:%s", photoID.String())
	if err := s.redis.Client.Incr(ctx, key).Err(); err != nil {
		return err
	}
	s.redis.Client.Expire(ctx, key, 30*24*time.Hour)
	return nil
}

func (s *CountService) DecrementPhotoLike(ctx context.Context, photoID domain.PhotoID) error {
	key := fmt.Sprintf("photo:likes:%s", photoID.String())
	return s.redis.Client.Decr(ctx, key).Err()
}

// SyncVideoLikesToDB - Redis video like-lary database-e ýaz
func (s *CountService) SyncVideoLikesToDB(ctx context.Context) error {
	keys, err := s.redis.Client.Keys(ctx, "video:likes:*").Result()
	if err != nil {
		return err
	}

	for _, key := range keys {
		videoIDStr := key[12:] // "video:likes:" - 12 harp

		count, err := s.redis.Client.Get(ctx, key).Int()
		if err != nil {
			continue
		}

		query := `UPDATE videos SET likes_count = $1 WHERE video_id = $2`
		_, err = s.db.Exec(ctx, query, count, videoIDStr)
		if err != nil {
			fmt.Printf("Sync video like error: %v\n", err)
		} else {
			fmt.Printf("Synced video %s: %d likes\n", videoIDStr, count)
		}
	}
	return nil
}

// SyncPhotoLikesToDB - Redis photo like-lary database-e ýaz
func (s *CountService) SyncPhotoLikesToDB(ctx context.Context) error {
	keys, err := s.redis.Client.Keys(ctx, "photo:likes:*").Result()
	if err != nil {
		return err
	}

	for _, key := range keys {
		photoIDStr := key[12:] // "photo:likes:" - 12 harp

		count, err := s.redis.Client.Get(ctx, key).Int()
		if err != nil {
			continue
		}

		query := `UPDATE photos SET likes_count = $1 WHERE photo_id = $2`
		_, err = s.db.Exec(ctx, query, count, photoIDStr)
		if err != nil {
			fmt.Printf("Sync photo like error: %v\n", err)
		} else {
			fmt.Printf("Synced photo %s: %d likes\n", photoIDStr, count)
		}
	}
	return nil
}
