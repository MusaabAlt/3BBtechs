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
    ],
    scrollBehavior() {
        return { top: 0 }
    }
})

export default router
