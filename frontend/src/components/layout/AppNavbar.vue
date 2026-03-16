<script setup>
import { ref } from 'vue'

const isMenuOpen = ref(false)
</script>

<template>
  <nav class="fixed top-0 w-full z-50 border-b border-slate-200 dark:border-slate-800 glass-nav">
    <div class="max-w-7xl mx-auto px-6 lg:px-10 h-24 flex items-center justify-between">
      <!-- logo (image-only link, larger and responsive) -->
      <router-link to="/" aria-label="Ana Sayfa" class="flex items-center group">
        <div class="h-16 w-16 md:h-20 md:w-20 lg:h-24 lg:w-24 flex items-center justify-center transition-transform duration-300 group-hover:scale-105">
          <img src="/logo.png" alt="3BB Logo" class="h-full w-auto object-contain" />
        </div>
      </router-link>
      
      <!-- Desktop Menu -->
      <div class="hidden md:flex items-center gap-12">
        <router-link to="/" class="nav-link">Ana Sayfa</router-link>
        <router-link to="/product" class="nav-link">Özellikleri</router-link>
        <router-link to="/about" class="nav-link">Hakkımızda</router-link>
        <router-link to="/iletisim" class="nav-link">İletişim</router-link>
        <router-link to="/blog" class="nav-link">Blog</router-link>
      </div>

      <!-- Mobile Menu Button -->
      <button 
        @click="isMenuOpen = !isMenuOpen"
        class="md:hidden flex flex-col gap-1.5 p-2 z-[60] relative"
        aria-label="Menüyü Aç"
      >
        <span 
          class="w-8 h-0.5 bg-slate-900 dark:bg-white transition-all duration-300"
          :class="{ 'rotate-45 translate-y-2': isMenuOpen }"
        ></span>
        <span 
          class="w-8 h-0.5 bg-slate-900 dark:bg-white transition-all duration-300"
          :class="{ 'opacity-0': isMenuOpen }"
        ></span>
        <span 
          class="w-8 h-0.5 bg-slate-900 dark:bg-white transition-all duration-300"
          :class="{ '-rotate-45 -translate-y-2': isMenuOpen }"
        ></span>
      </button>

      <!-- Mobile Menu Overlay -->
      <Transition
        enter-active-class="transition duration-300 ease-out"
        enter-from-class="opacity-0 scale-95"
        enter-to-class="opacity-100 scale-100"
        leave-active-class="transition duration-200 ease-in"
        leave-from-class="opacity-100 scale-100"
        leave-to-class="opacity-0 scale-95"
      >
        <div 
          v-if="isMenuOpen"
          class="fixed inset-0 z-50 bg-white/95 dark:bg-slate-950/95 backdrop-blur-xl flex flex-col items-center justify-center gap-8 md:hidden"
        >
          <router-link to="/" @click="isMenuOpen = false" class="mobile-nav-link">Ana Sayfa</router-link>
          <router-link to="/product" @click="isMenuOpen = false" class="mobile-nav-link">Özellikleri </router-link>
          <router-link to="/about" @click="isMenuOpen = false" class="mobile-nav-link">Hakkımızda</router-link>
          <router-link to="/iletisim" @click="isMenuOpen = false" class="mobile-nav-link">İletişim</router-link>
          <router-link to="/blog" @click="isMenuOpen = false" class="mobile-nav-link">Blog</router-link>
        </div>
      </Transition>
    </div>
  </nav>
</template>

<style scoped>
@reference "../../style.css";

.nav-link {
  @apply text-base font-bold hover:text-primary transition-all text-slate-900 dark:text-white uppercase tracking-wider relative py-2;
}

.nav-link::after {
  content: '';
  @apply absolute bottom-0 left-0 w-0 h-0.5 bg-primary transition-all duration-300;
}

.nav-link:hover::after,
.router-link-active.nav-link::after {
  @apply w-full;
}

.mobile-nav-link {
  @apply text-3xl font-bold text-slate-900 dark:text-white uppercase tracking-widest hover:text-primary transition-colors;
}

.router-link-active {
  @apply text-primary;
}
</style>
