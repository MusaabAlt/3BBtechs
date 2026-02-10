import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'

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
            name: 'product',
            component: () => import('../views/ProductView.vue'),
        },
        {
            path: '/specs',
            name: 'specs',
            component: () => import('../views/SpecsView.vue'),
        },
        {
            path: '/pricing',
            name: 'pricing',
            component: () => import('../views/PricingView.vue'),
        },
    ],
    scrollBehavior() {
        return { top: 0 }
    }
})

export default router
