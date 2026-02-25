<script setup>
// Footer logic if any
</script>

<template>
  <footer class="bg-slate-100 dark:bg-slate-900/50 border-t border-slate-200 dark:border-slate-800 py-20">
    <div class="max-w-7xl mx-auto px-6 lg:px-10">
      <div class="grid md:grid-cols-4 gap-12 mb-16">
        <div class="md:col-span-1">
          <div class="flex items-center gap-3 mb-6">
            <!-- slightly larger footer logo to match navbar scale -->
            <div class="h-10 w-10 flex items-center justify-center">
              <img src="/logo.png" alt="3BB Logo" class="h-full w-auto object-contain" />
            </div>
            <span class="text-lg font-bold tracking-tight">3BB TECH</span>
          </div>
          <p class="text-sm text-slate-500 dark:text-slate-400 leading-relaxed">
            Endüstriyel fermuar kesiminde hassas, yerli çözümler.
          </p>
        </div>
        <div>
          <h4 class="font-bold mb-6">Ürünler</h4>
          <ul class="space-y-4 text-sm text-slate-500 dark:text-slate-400">
            <li><router-link class="hover:text-primary transition-colors" to="/product">Fermuar kesimi v.01 </router-link></li>
          </ul>
        </div>
        <div>
          <h4 class="font-bold mb-6">Şirket</h4>
          <ul class="space-y-4 text-sm text-slate-500 dark:text-slate-400">
            <li><router-link class="hover:text-primary transition-colors" to="/about">Hakkımızda</router-link></li>

          </ul>
        </div>
        <div>
          <h4 class="font-bold mb-6">İletişim</h4>
          <ul class="space-y-4 text-sm text-slate-500 dark:text-slate-400">
            <li class="flex items-center gap-2">
              <span class="material-symbols-outlined text-xs text-primary">mail</span>
              <a href="mailto:info@3bbtechs.com">info@3bbtechs.com</a>
            </li>
            <li class="flex items-center gap-2">
              <span class="material-symbols-outlined text-xs text-primary">call</span>
              <a href="tel:+905345807722">+90 (534) 580 77 22</a>
            </li>
            <li class="flex items-start gap-2">
              <span class="material-symbols-outlined text-xs text-primary mt-1">location_on</span>
              <router-link to="/iletisim">Kemalpaşa Mah. 18 Sekbanlar Sok. No:16 Fatih/İstanbul</router-link>
            </li>
          </ul>
        </div>
      </div>
      <div class="pt-8 border-t border-slate-200 dark:border-slate-800 flex flex-col md:flex-row justify-between items-center gap-4 text-xs text-slate-500 dark:text-slate-400 uppercase tracking-widest">
        <span>© 2026 3BB TECH</span>
        <div class="flex gap-8">
          <a href="#">LinkedIn</a>
          <a href="#">YouTube</a>
        </div>
      </div>
    </div>
  </footer>
</template>
