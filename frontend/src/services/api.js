const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:3001/api/v1';

export const apiService = {
  async getPublishedPosts() {
    const response = await fetch(`${API_BASE_URL}/posts`);
    if (!response.ok) {
      throw new Error(`Error fetching posts: ${response.statusText}`);
    }
    const result = await response.json();
    return result.data; // Assuming your backend returns { success: true, data: [...] }
  },

  async getPostBySlug(slug) {
    const response = await fetch(`${API_BASE_URL}/posts/${slug}`);
    if (!response.ok) {
      throw new Error(`Error fetching post ${slug}: ${response.statusText}`);
    }
    const result = await response.json();
    return result.data;
  }
};
