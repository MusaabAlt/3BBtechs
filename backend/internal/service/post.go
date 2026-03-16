package service

import (
	"errors"
	"go-admin/internal/model"
	"go-admin/internal/viewmodel"
	"regexp"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PostService struct {
	db *gorm.DB
}

func NewPostService(db *gorm.DB) *PostService {
	return &PostService{db: db}
}

// generateSlug turns a title into a URL-friendly slug
func generateSlug(title string) string {
	slug := strings.ToLower(title)
	// Replace non-alphanumeric characters with hyphens
	re := regexp.MustCompile(`[^a-z0-9]+`)
	slug = re.ReplaceAllString(slug, "-")
	return strings.Trim(slug, "-")
}

func (s *PostService) ensureUniqueSlug(baseSlug string) string {
	slug := baseSlug
	var count int64
	s.db.Model(&model.Post{}).Where("slug = ?", slug).Count(&count)

	if count > 0 {
		suffix := 1
		for {
			newSlug := slug + "-" + string(rune('0'+suffix))
			s.db.Model(&model.Post{}).Where("slug = ?", newSlug).Count(&count)
			if count == 0 {
				return newSlug
			}
			suffix++
		}
	}
	return slug
}

func (s *PostService) CreatePost(req *viewmodel.CreatePostRequest) (*model.Post, error) {
	if req.Title == "" || req.Content == "" {
		return nil, errors.New("title and content are required")
	}

	baseSlug := generateSlug(req.Title)
	uniqueSlug := s.ensureUniqueSlug(baseSlug)

	post := &model.Post{
		Title:           req.Title,
		Slug:            uniqueSlug,
		Content:         req.Content,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		IsPublished:     req.IsPublished,
	}

	if req.IsPublished {
		now := time.Now()
		post.PublishedAt = &now
	}

	if err := s.db.Create(post).Error; err != nil {
		return nil, err
	}
	return post, nil
}

func (s *PostService) GetPostBySlug(slug string) (*model.Post, error) {
	var post model.Post
	if err := s.db.Where("slug = ?", slug).First(&post).Error; err != nil {
		return nil, errors.New("post not found")
	}
	return &post, nil
}

func (s *PostService) ListPublishedPosts() ([]model.Post, error) {
	var posts []model.Post
	if err := s.db.Where("is_published = ?", true).Order("published_at desc").Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}
