<script setup>
// Footer logic if any
</script>

<template>
  <footer class="bg-slate-100 dark:bg-slate-900/50 border-t border-slate-200 dark:border-slate-800 py-20">
    <div class="max-w-7xl mx-auto px-6 lg:px-10">
      <div class="grid md:grid-cols-4 gap-12 mb-16">
        <div class="md:col-span-1">
          <div class="flex items-center gap-3 mb-6">
            <div class="bg-primary p-1.5 rounded">
              <svg class="w-5 h-5 text-white" fill="none" viewbox="0 0 48 48" xmlns="http://www.w3.org/2000/svg">
                <path d="M44 4H30.6666V17.3334H17.3334V30.6666H4V44H44V4Z" fill="currentColor"></path>
              </svg>
            </div>
            <span class="text-lg font-bold tracking-tight">ZIP CUTTER</span>
          </div>
          <p class="text-sm text-slate-500 dark:text-slate-400 leading-relaxed">
            Leading the global transition to automated industrial textile manufacturing with precision-engineered cutting hardware.
          </p>
        </div>
        <div>
          <h4 class="font-bold mb-6">Products</h4>
          <ul class="space-y-4 text-sm text-slate-500 dark:text-slate-400">
            <li><router-link class="hover:text-primary transition-colors" to="/product">ZC-1000 Standard</router-link></li>
            <li><router-link class="hover:text-primary transition-colors" to="/product">ZC-2000 High-Speed</router-link></li>
            <li><router-link class="hover:text-primary transition-colors" to="/product">ZC-Pro Custom</router-link></li>
            <li><a class="hover:text-primary transition-colors" href="#">Accessories</a></li>
          </ul>
        </div>
        <div>
          <h4 class="font-bold mb-6">Company</h4>
          <ul class="space-y-4 text-sm text-slate-500 dark:text-slate-400">
            <li><router-link class="hover:text-primary transition-colors" to="/about">About Us</router-link></li>
            <li><router-link class="hover:text-primary transition-colors" to="/case-studies">Case Studies</router-link></li>
            <li><router-link class="hover:text-primary transition-colors" to="/privacy-policy">Privacy Policy</router-link></li>
            <li><router-link class="hover:text-primary transition-colors" to="/terms-of-service">Terms of Service</router-link></li>
          </ul>
        </div>
        <div>
          <h4 class="font-bold mb-6">Newsletter</h4>
          <p class="text-sm text-slate-500 dark:text-slate-400 mb-4">Industrial news and technical updates.</p>
          <div class="flex gap-2">
            <input class="bg-white dark:bg-slate-800 border-slate-200 dark:border-slate-700 rounded-lg text-sm w-full focus:ring-primary focus:border-primary px-3" placeholder="Email" type="email"/>
            <button class="bg-primary p-2 rounded-lg text-white flex items-center justify-center">
              <span class="material-symbols-outlined">send</span>
            </button>
          </div>
        </div>
      </div>
      <div class="pt-8 border-t border-slate-200 dark:border-slate-800 flex flex-col md:flex-row justify-between items-center gap-4 text-xs text-slate-500 dark:text-slate-400 uppercase tracking-widest">
        <span>© 2024 Zip Cutter Technologies Inc.</span>
        <div class="flex gap-8">
          <a href="#">LinkedIn</a>
          <a href="#">Twitter</a>
          <a href="#">YouTube</a>
        </div>
      </div>
    </div>
  </footer>
</template>
