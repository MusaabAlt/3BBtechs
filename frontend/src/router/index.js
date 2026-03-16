import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import BlogListView from '../views/BlogListView.vue'
import BlogPostView from '../views/BlogPostView.vue'

const router = createRouter({
    history: createWebHistory(import.meta.env.BASE_URL),
    routes: [
        {
            path: '/',
            name: 'home',
            component: HomeView,
        },
        {
            path: '/product',
            name: 'urun',
            component: () => import('../views/ProductView.vue'),
        },


        {
            path: '/about',
            name: 'about',
            component: () => import('../views/AboutView.vue'),
        },
        {
            path: '/iletisim',
            name: 'iletisim',
            component: () => import('../views/IletisimView.vue'),
        },
        {
            path: '/blog',
            name: 'blog',
            component: BlogListView,
        },
        {
            path: '/blog/:slug',
            name: 'blog-post',
            component: BlogPostView,
        },
    ],
    scrollBehavior() {
        return { top: 0 }
    }
})

export default router
