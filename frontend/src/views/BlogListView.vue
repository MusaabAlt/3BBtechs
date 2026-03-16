<script setup>
import { ref, onMounted } from 'vue';
import { apiService } from '../services/api';

const posts = ref([]);
const loading = ref(true);
const error = ref(null);

onMounted(async () => {
  try {
    posts.value = await apiService.getPublishedPosts();
  } catch (err) {
    error.value = err.message;
  } finally {
    loading.value = false;
  }
});

const formatDate = (dateStr) => {
  if (!dateStr) return '';
  return new Date(dateStr).toLocaleDateString('tr-TR', {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  });
};
</script>

<template>
  <div class="pt-32 pb-24 min-h-screen bg-slate-50 dark:bg-[#0c111d]">
    <div class="max-w-7xl mx-auto px-6 lg:px-10">
      <div class="text-center mb-16">
        <h1 class="text-5xl font-bold mb-6">Blog & <span class="text-primary">Haberler</span></h1>
        <p class="text-lg text-slate-500 dark:text-slate-400 max-w-2xl mx-auto">Sektörden son gelişmeler, güncellemeler ve rehberler.</p>
      </div>

      <div v-if="loading" class="flex justify-center items-center py-20">
        <span class="relative flex h-10 w-10">
          <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-primary opacity-75"></span>
          <span class="relative inline-flex rounded-full h-10 w-10 bg-primary"></span>
        </span>
      </div>
      
      <div v-else-if="error" class="bg-red-50 text-red-500 p-8 rounded-2xl text-center border border-red-200">
        {{ error }}
      </div>

      <div v-else-if="posts.length === 0" class="text-center py-20 text-slate-500">
        Henüz yayınlanan bir yazı bulunmuyor.
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-8">
        <router-link 
          v-for="post in posts" 
          :key="post.id" 
          :to="'/blog/' + post.slug"
          class="group bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-3xl overflow-hidden hover:shadow-xl hover:shadow-primary/10 transition-all duration-300 flex flex-col"
        >
          <div class="p-8 flex-grow">
            <div class="text-sm text-slate-400 mb-4">{{ formatDate(post.published_at || post.created_at) }}</div>
            <h2 class="text-2xl font-bold mb-4 group-hover:text-primary transition-colors line-clamp-2">
              {{ post.title }}
            </h2>
            <p class="text-slate-500 dark:text-slate-400 line-clamp-3">
              {{ post.meta_description || post.content.substring(0, 120) + '...' }}
            </p>
          </div>
          <div class="px-8 pb-8 mt-auto">
            <span class="text-primary font-bold inline-flex items-center gap-2 group-hover:translate-x-2 transition-transform">
              Devamını Oku <span class="material-symbols-outlined text-sm">arrow_forward</span>
            </span>
          </div>
        </router-link>
      </div>
    </div>
  </div>
</template>
