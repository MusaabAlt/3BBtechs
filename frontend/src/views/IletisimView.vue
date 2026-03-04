<template>
  <div class="pt-20">
    <section class="py-24 bg-background-light dark:bg-background-dark">
      <div class="max-w-7xl mx-auto px-6 lg:px-10">
        <div class="text-center mb-12">
          <h1 class="text-4xl font-bold">İletişim</h1>
          <p class="text-slate-500 dark:text-slate-400 max-w-2xl mx-auto mt-4">Bize ulaşın — satış, destek veya genel bilgi için aşağıdaki yollardan iletişime geçebilirsiniz.</p>
        </div>

        <div class="grid md:grid-cols-2 gap-8 items-start mb-16">
          <div class="space-y-6">
            <div class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 hover:shadow-lg transition-shadow">
              <div class="flex items-center gap-4 mb-4">
                <div class="bg-primary/10 p-3 rounded-xl">
                  <span class="material-symbols-outlined text-primary">mail</span>
                </div>
                <div>
                  <h3 class="font-bold">E-posta</h3>
                  <p class="text-sm text-slate-500 dark:text-slate-400">Teklif veya ürün bilgisi için:</p>
                </div>
              </div>
              <a class="text-primary font-medium block ml-14" href="mailto:info@3bbtechs.com">info@3bbtechs.com</a>
            </div>

            <div class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 hover:shadow-lg transition-shadow">
              <div class="flex items-center gap-4 mb-4">
                <div class="bg-primary/10 p-3 rounded-xl">
                  <span class="material-symbols-outlined text-primary">call</span>
                </div>
                <div>
                  <h3 class="font-bold">Telefon</h3>
                  <p class="text-sm text-slate-500 dark:text-slate-400">Çağrı ve WhatsApp:</p>
                </div>
              </div>
              <a class="text-primary font-medium block ml-14" href="tel:+905345807722">+90 (534) 580 77 22</a>
            </div>

            <div class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 hover:shadow-lg transition-shadow">
              <div class="flex items-center gap-4 mb-4">
                <div class="bg-primary/10 p-3 rounded-xl">
                  <span class="material-symbols-outlined text-primary">location_on</span>
                </div>
                <div>
                  <h3 class="font-bold">Adres</h3>
                  <p class="text-sm text-slate-500 dark:text-slate-400">Fabrika / merkez adresimiz:</p>
                </div>
              </div>
              <p class="ml-14 text-slate-600 dark:text-slate-300">Kemalpaşa Mah. 18 Sekbanlar Sok. No:16<br/>Fatih / İstanbul</p>
            </div>
          </div>

          <div>
            <div class="p-6 rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm">
              <h3 class="font-bold mb-6 flex items-center gap-2">
                <span class="material-symbols-outlined text-primary">send</span>
                İletişim Formu
              </h3>
              <form class="space-y-4" @submit.prevent>
                <div class="grid grid-cols-2 gap-4">
                  <div>
                    <label class="block text-sm font-medium mb-2">Adınız</label>
                    <input class="w-full rounded-lg border border-slate-200 dark:border-slate-700 px-3 py-2.5 bg-slate-50 dark:bg-slate-800 focus:ring-2 focus:ring-primary/20 outline-none transition-all" />
                  </div>
                  <div>
                    <label class="block text-sm font-medium mb-2">E-posta</label>
                    <input class="w-full rounded-lg border border-slate-200 dark:border-slate-700 px-3 py-2.5 bg-slate-50 dark:bg-slate-800 focus:ring-2 focus:ring-primary/20 outline-none transition-all" />
                  </div>
                </div>
                <div>
                  <label class="block text-sm font-medium mb-2">Mesajınız</label>
                  <textarea class="w-full rounded-lg border border-slate-200 dark:border-slate-700 px-3 py-2.5 bg-slate-50 dark:bg-slate-800 h-32 focus:ring-2 focus:ring-primary/20 outline-none transition-all"></textarea>
                </div>
                <div>
                  <button class="w-full bg-primary text-white px-6 py-3 rounded-xl font-bold hover:bg-primary-dark transition-colors shadow-lg shadow-primary/20">Gönder</button>
                </div>
              </form>
            </div>
          </div>
        </div>

        <!-- Google Maps Section -->
        <div class="relative group mt-12 overflow-hidden rounded-3xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 shadow-xl">
          <div class="absolute inset-x-0 top-0 h-1 bg-gradient-to-r from-primary/0 via-primary to-primary/0 z-10"></div>
          <div class="p-4 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between bg-slate-50/50 dark:bg-slate-800/50 backdrop-blur-sm">
            <div class="flex items-center gap-3">
              <span class="material-symbols-outlined text-primary">map</span>
              <span class="font-bold">Konum</span>
            </div>
            <a href="https://maps.app.goo.gl/KBV6pbeeETf3ziXY6" target="_blank" class="text-sm text-primary hover:underline flex items-center gap-1">
              Google Haritalarda Aç
              <span class="material-symbols-outlined text-[16px]">open_in_new</span>
            </a>
          </div>
          <div class="aspect-[16/9] lg:aspect-[21/9] w-full relative">
            <iframe 
              src="https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3010.518651877409!2d28.956793676839555!3d41.0139196713498!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x14cab9892c90962b%3A0x6b77227d82e185e7!2s3BB%20TECH!5e0!3m2!1sen!2str!4v1740486200000!5m2!1sen!2str" 
              class="absolute inset-0 w-full h-full dark:invert-[0.85] dark:hue-rotate-[180deg] grayscale-[0.2]"
              style="border:0;" 
              allowfullscreen="" 
              loading="lazy" 
              referrerpolicy="no-referrer-when-downgrade">
            </iframe>
          </div>
        </div>

        <div class="mt-8 text-sm text-slate-500 dark:text-slate-400 text-center">
          <p>Telefon veya e-posta ile hızlı destek almak için lütfen iletişime geçin. Form üzerinden gönderilen bilgiler gizli tutulur.</p>
        </div>
      </div>
    </section>
  </div>
</template>

