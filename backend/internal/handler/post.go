package handler

import (
	"go-admin/internal/service"
	"go-admin/internal/util"
	"go-admin/internal/viewmodel"

	"github.com/gofiber/fiber/v3"
)

type PostController struct {
	postService *service.PostService
}

func NewPostController(postService *service.PostService) *PostController {
	return &PostController{postService: postService}
}

// CreatePost creates a new blog post
func (h *PostController) CreatePost(c fiber.Ctx) error {
	var req viewmodel.CreatePostRequest
	if err := c.Bind().JSON(&req); err != nil {
		return util.ValidationErrorResponse(c, "Invalid input data")
	}

	post, err := h.postService.CreatePost(&req)
	if err != nil {
		return util.ErrorResponse(c, 400, err.Error())
	}

	res := viewmodel.PostResponse{
		ID:              post.ID,
		Title:           post.Title,
		Slug:            post.Slug,
		Content:         post.Content,
		MetaTitle:       post.MetaTitle,
		MetaDescription: post.MetaDescription,
		IsPublished:     post.IsPublished,
		PublishedAt:     post.PublishedAt,
		CreatedAt:       post.CreatedAt,
		UpdatedAt:       post.UpdatedAt,
	}

	return util.SuccessResponse(c, res, "Post created successfully")
}

// GetPostBySlug fetches a blog post by its SEO-friendly URL
func (h *PostController) GetPostBySlug(c fiber.Ctx) error {
	slug := c.Params("slug")
	post, err := h.postService.GetPostBySlug(slug)
	if err != nil {
		return util.ErrorResponse(c, 404, "Post not found")
	}

	res := viewmodel.PostResponse{
		ID:              post.ID,
		Title:           post.Title,
		Slug:            post.Slug,
		Content:         post.Content,
		MetaTitle:       post.MetaTitle,
		MetaDescription: post.MetaDescription,
		IsPublished:     post.IsPublished,
		PublishedAt:     post.PublishedAt,
		CreatedAt:       post.CreatedAt,
		UpdatedAt:       post.UpdatedAt,
	}

	return util.SuccessResponse(c, res, "Post fetched successfully")
}

// ListPublishedPosts gets all published blog posts
func (h *PostController) ListPublishedPosts(c fiber.Ctx) error {
	posts, err := h.postService.ListPublishedPosts()
	if err != nil {
		return util.ErrorResponse(c, 500, "Failed to fetch posts")
	}

	var results []viewmodel.PostResponse
	for _, post := range posts {
		results = append(results, viewmodel.PostResponse{
			ID:              post.ID,
			Title:           post.Title,
			Slug:            post.Slug,
			Content:         post.Content,
			MetaTitle:       post.MetaTitle,
			MetaDescription: post.MetaDescription,
			IsPublished:     post.IsPublished,
			PublishedAt:     post.PublishedAt,
			CreatedAt:       post.CreatedAt,
			UpdatedAt:       post.UpdatedAt,
		})
	}

	return util.SuccessResponse(c, results, "Posts fetched successfully")
}
