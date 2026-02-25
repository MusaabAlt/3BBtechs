<script setup>
import Product3DViewer from '../components/Product3DViewer.vue'
// HomeView content updated from V2 source
</script>

<template>
  <div class="pt-20">
    <!-- Hero Section -->
    <section class="relative py-20 lg:py-32 overflow-hidden" id="product">
      <div class="max-w-7xl mx-auto px-6 lg:px-10">
        <div class="grid md:grid-cols-12 gap-12 items-stretch">
          <div class="md:col-span-6 lg:col-span-6 flex flex-col justify-center">
            <div
              class="inline-flex self-start w-max items-center gap-2 px-4 py-2 rounded-full bg-primary/10 border border-primary/20 text-primary text-xs font-bold uppercase tracking-wider mb-6">
              <span class="relative flex h-2 w-2">
                <span
                  class="animate-ping absolute inline-flex h-full w-full rounded-full bg-primary opacity-75"></span>
                <span class="relative inline-flex rounded-full h-2 w-2 bg-primary"></span>
              </span>
              Yeni: Endüstriyel Seri v1.0
            </div>
            <h1 class="text-5xl lg:text-7xl font-bold leading-[1.1] mb-8 tracking-tight">
              Fermuar kesimi — <span class="text-primary">Hızlı. Temiz. Ekonomik. yerli üretim..</span>
            </h1>
            <p class="text-lg text-slate-500 dark:text-slate-400 max-w-2xl mb-10 leading-relaxed">
              Fabrika üretim hattınızı dünyanın en verimli endüstriyel fermuar kesim makinesi ile dönüştürün. Yüksek hacimli üretim ortamları için tasarlanmış hassas mühendislik çözümü.
            </p>
            <div class="flex flex-col sm:flex-row gap-4">
              <router-link to="/iletisim"
                class="bg-primary text-white px-8 py-4 rounded-xl text-lg font-bold hover:scale-[1.02] transition-transform flex items-center justify-center">
                Başlayın
              </router-link>
              <button
                class="border border-slate-300 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 px-8 py-4 rounded-xl text-lg font-bold transition-colors">
                Demoyu İzleyin
              </button>
            </div>
          </div>
          <div class="md:col-span-6 lg:col-span-6 relative flex items-center">
            <div
              class="relative z-10 rounded-[2.5rem] overflow-hidden border border-slate-200 dark:border-slate-800 bg-slate-100 dark:bg-slate-900 shadow-2xl group transition-all duration-500 hover:shadow-primary/20 w-full">
              <img class="w-full h-auto max-w-full block opacity-95 transition-transform duration-700 group-hover:scale-105"
                alt="Zip Cutter Industrial Machine"
                src="/product.png" />
              <div class="absolute inset-0 bg-gradient-to-t from-background-dark/80 via-transparent to-transparent opacity-60 group-hover:opacity-40 transition-opacity"></div>
              
              <!-- Badge or overlay for "Full Widget" feel -->
              <div class="absolute bottom-8 left-8 right-8 p-6 bg-white/10 backdrop-blur-md rounded-2xl border border-white/20 transform translate-y-4 opacity-0 group-hover:translate-y-0 group-hover:opacity-100 transition-all duration-500">
                <p class="text-white font-bold text-lg mb-1">Zip Cutter v1.0</p>
                <p class="text-white/80 text-sm">Endüstriyel Verimlilik ve Hassas Kesim Çözümleri</p>
              </div>
            </div>
            <!-- Abstract Design Element -->
            <div class="absolute -top-10 -right-10 w-64 h-64 bg-primary/20 rounded-full blur-[100px] -z-10">
            </div>
            <div
              class="absolute -bottom-10 -left-10 w-64 h-64 bg-primary/10 rounded-full blur-[100px] -z-10">
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 3D Viewer Section -->
    <section class="py-12">
      <div class="max-w-7xl mx-auto px-6 lg:px-10">
        <div class="rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-800 shadow-lg">
          <Product3DViewer />
        </div>
      </div>
    </section>

    <!-- Trust Badges & Metrics -->
    <section class="border-y border-slate-200 dark:border-slate-800 bg-white dark:bg-[#0c111d]">
      <div class="max-w-7xl mx-auto">
        <div
          class="grid grid-cols-1 md:grid-cols-3 divide-y md:divide-y-0 md:divide-x border-slate-200 dark:border-slate-800">
          <div class="p-8 flex items-center gap-5">
            <div class="size-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary">
              <span class="material-symbols-outlined text-3xl">shield_with_heart</span>
            </div>
            <div>
              <h3 class="font-bold text-lg">Fabrika Standardında</h3>
              <p class="text-sm text-slate-500 dark:text-slate-400">7/24 ağır hizmet operasyonları için tasarlanmıştır</p>
            </div>
          </div>
          <div class="p-8 flex items-center gap-5">
            <div class="size-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary">
              <span class="material-symbols-outlined text-3xl">savings</span>
            </div>
            <div>
              <h3 class="font-bold text-lg">Tasarruf</h3>
              <p class="text-sm text-slate-500 dark:text-slate-400">Piyasadan kat kat daha ucuz</p>
            </div>
          </div>
          <div class="p-8 flex items-center gap-5">
            <div class="size-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary">
              <span class="material-symbols-outlined text-3xl">build_circle</span>
            </div>
            <div>
              <h3 class="font-bold text-lg">Kolay Bakım</h3>
              <p class="text-sm text-slate-500 dark:text-slate-400">Aletsiz bıçak değişimi</p>
            </div>
          </div>
        </div>
        <div
          class="grid grid-cols-1 md:grid-cols-3 gap-6 p-8 lg:p-10 border-t border-slate-200 dark:border-slate-800">
          <div
            class="bg-slate-50 dark:bg-slate-900/50 p-8 rounded-2xl border border-slate-200 dark:border-slate-800">
            <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-2 uppercase tracking-wide">
              Sürme Hızlar</p>
            <div class="flex items-end gap-3">
              <h4 class="text-4xl font-bold">2.51cm/s</h4>
              <span class="text-emerald-500 font-bold mb-1 flex items-center text-sm">
                <span class="material-symbols-outlined text-sm"></span>
              </span>
            </div>
          </div>
          <div
            class="bg-slate-50 dark:bg-slate-900/50 p-8 rounded-2xl border border-slate-200 dark:border-slate-800">
            <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-2 uppercase tracking-wide">
              Kesme Hızları</p>
            <div class="flex items-end gap-3">
              <h4 class="text-4xl font-bold">1.5sn</h4>
              <span class="text-emerald-500 font-bold mb-1 flex items-center text-sm">

              </span>
            </div>
          </div>
          <div
            class="bg-slate-50 dark:bg-slate-900/50 p-8 rounded-2xl border border-slate-200 dark:border-slate-800">
            <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-2 uppercase tracking-wide">
              İşaretleme Hızları</p>
            <div class="flex items-end gap-3">
              <h4 class="text-4xl font-bold">&lt; 2sn </h4>
              <span class="text-orange-500 font-bold mb-1 flex items-center text-sm">

              </span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Problem vs Solution -->
    <section class="py-24">
      <div class="max-w-7xl mx-auto px-6 lg:px-10">
        <div class="text-center mb-20">
          <h2 class="text-4xl font-bold mb-4">Manuel Zorluk vs. Zip Cutter Çözümü</h2>
          <p class="text-slate-500 dark:text-slate-400 max-w-2xl mx-auto">Üretim darboğazlarınızı kârlı merkezlere nasıl dönüştürdüğümüzü görün.</p>
        </div>
        <div
          class="grid md:grid-cols-2 gap-px bg-slate-200 dark:bg-slate-800 rounded-3xl overflow-hidden border border-slate-200 dark:border-slate-800 shadow-2xl">
          <!-- Manual Side -->
          <div class="bg-white dark:bg-slate-900 p-10 lg:p-16">
            <div class="flex items-center gap-3 text-red-500 font-bold mb-8">
              <span class="material-symbols-outlined">error</span>
             MANUEL SÜREÇ
            </div>
            <ul class="space-y-8">
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-red-500 shrink-0">close</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">İnsan Yorgunluğu</h4>
                  <p class="text-slate-500 dark:text-slate-400">Yalnızca 4 saatlik manuel kesim çalışmasından sonra doğruluk %30 oranında düşer.</p>
                </div>
              </li>
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-red-500 shrink-0">close</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Yüksek Malzeme İsrafı</h4>
                  <p class="text-slate-500 dark:text-slate-400">Manuel ölçüm, rulo başına ortalama %8 malzeme kaybına yol açar.</p>
                </div>
              </li>
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-red-500 shrink-0">close</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Güvenlik Riskleri
</h4>
                  <p class="text-slate-500 dark:text-slate-400">Açıkta kalan bıçaklar ve tekrarlayan zorlanma yaralanmaları, fabrikalarda yaygın tehlikelerdir.</p>
                </div>
              </li>
            </ul>
          </div>
          <!-- Zip Cutter Side -->
          <div class="bg-slate-50 dark:bg-[#0c111d] p-10 lg:p-16">
            <div class="flex items-center gap-3 text-primary font-bold mb-8">
              <span class="material-symbols-outlined">check_circle</span>
              ZIP CUTTER SİSTEMİ
            </div>
            <ul class="space-y-8">
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-primary shrink-0">done_all</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Tutarlı Hassasiyet</h4>
                  <p class="text-slate-500 dark:text-slate-400">Robotik lazer kılavuzlu kesim, her parçanın milimetre hassasiyetinde birebir aynı olmasını sağlar.</p>
                </div>
              </li>
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-primary shrink-0">done_all</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Sıfır Atık</h4>
                  <p class="text-slate-500 dark:text-slate-400">Yazılımımız, her rulonun %99,9’unu kullanmak için en uygun kesim noktalarını hesaplar.</p>
                </div>
              </li>
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-primary shrink-0">done_all</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Tam Kapalı Güvenlik</h4>
                  <p class="text-slate-500 dark:text-slate-400">Otomatik koruma sistemleri ve acil durdurma mekanizmaları, tüm uluslararası güvenlik standartlarını aşar.</p>
                </div>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </section>

    <!-- CTA Section -->
    <section class="py-24">
      <div class="max-w-7xl mx-auto px-6 lg:px-10">
        <div class="bg-primary rounded-3xl p-10 lg:p-20 relative overflow-hidden text-center text-white">
          <!-- Abstract Background Pattern -->
          <div class="absolute inset-0 opacity-10 pointer-events-none"
            style="background-image: radial-gradient(circle at 2px 2px, white 1px, transparent 0); background-size: 40px 40px;">
          </div>
          <h2 class="text-4xl lg:text-5xl font-bold mb-6 relative z-10">Üretim kapasitenizi ikiye katlamaya hazır mısınız?
</h2>
          <p class="text-white/80 text-lg max-w-2xl mx-auto mb-10 relative z-10">
            Üretim hatlarını geliştirmeyi hedefleyen ve Zip Cutter endüstriyel sistemini değerlendiren firmalar arasına siz de katılın.
          </p>
          <div class="flex flex-col sm:flex-row justify-center gap-4 relative z-10">
            <router-link to="/iletisim"
              class="bg-white text-primary px-10 py-4 rounded-xl font-bold text-lg hover:bg-slate-100 transition-colors flex items-center justify-center">
              Teklif Alın
            </router-link>
            <a href="https://wa.me/905345807722?text=Merhaba%2C%20ben%203BBTech%20web sitesinden%20geldim."
               target="_blank"
               class="inline-block bg-primary/20 border border-white/30 backdrop-blur-sm px-10 py-4 rounded-xl font-bold text-lg hover:bg-white/10 transition-colors">
               Mühendis ile Görüşün
            </a>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
