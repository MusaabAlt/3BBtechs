<script setup>
import { ref, onMounted } from 'vue';
import { useRoute } from 'vue-router';
import { apiService } from '../services/api';

const route = useRoute();
const post = ref(null);
const loading = ref(true);
const error = ref(null);

onMounted(async () => {
  try {
    post.value = await apiService.getPostBySlug(route.params.slug);
    
    // Quick SEO manipulation if supported by local structure
    if (post.value) {
      document.title = post.value.meta_title || post.value.title;
      const metaDesc = document.querySelector('meta[name="description"]');
      if (metaDesc && post.value.meta_description) {
        metaDesc.setAttribute("content", post.value.meta_description);
      }
    }
  } catch (err) {
    error.value = "Blog yazısı bulunamadı.";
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
  <div class="pt-32 pb-24 min-h-screen bg-white dark:bg-[#0c111d]">
    <div class="max-w-3xl mx-auto px-6 lg:px-8">
      
      <div v-if="loading" class="flex justify-center items-center py-32">
        <span class="relative flex h-10 w-10">
          <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-primary opacity-75"></span>
          <span class="relative inline-flex rounded-full h-10 w-10 bg-primary"></span>
        </span>
      </div>
      
      <div v-else-if="error" class="text-center py-32">
        <h1 class="text-4xl font-bold mb-6">404</h1>
        <p class="text-slate-500 mb-8">{{ error }}</p>
        <router-link to="/blog" class="bg-primary text-white px-8 py-3 rounded-xl font-bold">
          Blog'a Dön
        </router-link>
      </div>

      <article v-else class="prose prose-lg dark:prose-invert prose-primary max-w-none">
        <router-link to="/blog" class="inline-flex items-center gap-2 text-sm text-slate-500 hover:text-primary transition-colors mb-10 no-underline font-semibold tracking-wide uppercase">
          <span class="material-symbols-outlined text-sm">arrow_back</span>
          Blog'a Dön
        </router-link>
        
        <header class="mb-14">
          <div class="text-slate-500 mb-6 font-medium tracking-wide">
            {{ formatDate(post.published_at || post.created_at) }}
          </div>
          <h1 class="text-4xl lg:text-5xl font-extrabold leading-tight mb-6">
            {{ post.title }}
          </h1>
        </header>

        <div class="text-slate-700 dark:text-slate-300 leading-relaxed whitespace-pre-wrap">
          <!-- Realistically, you would parse markdown here. Since we have raw text/html content: -->
          {{ post.content }}
        </div>
      </article>
    </div>
  </div>
</template>
