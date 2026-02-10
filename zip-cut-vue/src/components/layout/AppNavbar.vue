<script setup>
import { ref } from 'vue'

const isMenuOpen = ref(false)
</script>

<template>
  <nav class="fixed top-0 w-full z-50 border-b border-slate-200 dark:border-slate-800 glass-nav">
    <div class="max-w-7xl mx-auto px-6 lg:px-10 h-20 flex items-center justify-between">
      <router-link to="/" class="flex items-center gap-3">
        <div class="bg-primary p-1.5 rounded">
          <svg class="w-6 h-6 text-white" fill="none" viewbox="0 0 48 48" xmlns="http://www.w3.org/2000/svg">
            <path d="M44 4H30.6666V17.3334H17.3334V30.6666H4V44H44V4Z" fill="currentColor"></path>
          </svg>
        </div>
        <span class="text-xl font-bold tracking-tight">ZIP CUTTER</span>
      </router-link>
      
      <div class="hidden md:flex items-center gap-10">
        <router-link to="/product" class="text-sm font-bold hover:text-primary transition-colors text-slate-900 dark:text-white uppercase tracking-tight">Product</router-link>
        <router-link to="/specs" class="text-sm font-bold hover:text-primary transition-colors text-slate-900 dark:text-white uppercase tracking-tight">Specs</router-link>
        <router-link to="/" class="text-sm font-bold hover:text-primary transition-colors text-slate-900 dark:text-white uppercase tracking-tight">How it Works</router-link>
        <a class="text-sm font-bold hover:text-primary transition-colors text-slate-900 dark:text-white uppercase tracking-tight" href="#">Support</a>
      </div>

      <div>
        <router-link to="/pricing"
          class="bg-primary hover:bg-primary/90 text-white px-6 py-2.5 rounded-lg text-sm font-bold transition-all shadow-lg shadow-primary/20">
          Request a Quote
        </router-link>
      </div>
    </div>
  </nav>
</template>

<style scoped>
@reference "../../style.css";

.router-link-active {
  @apply text-primary;
}
</style>
