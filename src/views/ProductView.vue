<script setup>
// Template-only component: "TEKNİK ÖZELLİKLERİ"
</script>

<template>
  <section class="w-full bg-[#0b1220] text-slate-100 py-16">
    <div class="mx-auto px-6 max-w-[1200px]">
      <!-- Heading visible -->
      <h2 class="text-center text-3xl sm:text-4xl font-extrabold tracking-tight text-slate-100 mb-10 mt-16">
        TEKNİK ÖZELLİKLERİ
      </h2>

      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        <!-- Boyutlar -->
        <article class="card">
          <h3 class="card-title">Boyutlar</h3>
          <dl class="space-y-3">
            <div>
              <dt class="card-dt">Uzunluk</dt>
              <dd class="card-dd">645 mm</dd>
            </div>
            <div>
              <dt class="card-dt">Yükseklik</dt>
              <dd class="card-dd">270 mm</dd>
            </div>
            <div>
              <dt class="card-dt">Derinlik</dt>
              <dd class="card-dd">307 mm</dd>
            </div>
          </dl>
        </article>

        <!-- Fiziksel -->
        <article class="card">
          <h3 class="card-title">Fiziksel</h3>
          <dl class="space-y-3">
            <div>
              <dt class="card-dt">Bıçak</dt>
              <dd class="card-dd">Sanayi tipi sıcak kesim</dd>
            </div>
            <div>
              <dt class="card-dt">Gövde Malzemesi</dt>
              <dd class="card-dd">3 mm sac</dd>
            </div>
            <div>
              <dt class="card-dt">Ağırlık</dt>
              <dd class="card-dd">≈ 23 kg</dd>
            </div>
            <div>
              <dt class="card-dt">Soğutma Sistemi</dt>
              <dd class="card-dd">Fanlı havalandırma</dd>
            </div>
          </dl>
        </article>

        <!-- Elektrik -->
        <article class="card">
          <h3 class="card-title">Elektrik</h3>
          <dl class="space-y-3">
            <div>
              <dt class="card-dt">Frekans</dt>
              <dd class="card-dd">50–60 Hz</dd>
            </div>
            <div>
              <dt class="card-dt">Güç Kaynağı</dt>
              <dd class="card-dd">220 V</dd>
            </div>
            <div>
              <dt class="card-dt">Rezistans</dt>
              <dd class="card-dd">220 V 400 W seramik ısıtıcı</dd>
            </div>
            <div>
              <dt class="card-dt">Fan</dt>
              <dd class="card-dd">12 V DC, 80 × 80 mm</dd>
            </div>
            <div>
              <dt class="card-dt">Anahtar</dt>
              <dd class="card-dd">Konum sıfırlama özellikli</dd>
            </div>
          </dl>
        </article>

        <!-- Motor & Kontrol -->
        <article class="card">
          <h3 class="card-title">Motor & Kontrol</h3>
          <dl class="space-y-3">
            <div>
              <dt class="card-dt">Tork</dt>
              <dd class="card-dd">2.2 Nm</dd>
            </div>
            <div>
              <dt class="card-dt">Motor Hızı</dt>
              <dd class="card-dd">200–300 rpm</dd>
            </div>
            <div>
              <dt class="card-dt">Kontrol Sistemi</dt>
              <dd class="card-dd">Teensy tabanlı</dd>
            </div>
            <div>
              <dt class="card-dt">Güç Tüketimi</dt>
              <dd class="card-dd">24 V, 3 A (≈ 288 W)</dd>
            </div>
          </dl>
        </article>

        <!-- Arayüz -->
        <article class="card">
          <h3 class="card-title">Arayüz</h3>
          <dl class="space-y-3">
            <div>
              <dt class="card-dt">Arayüz</dt>
              <dd class="card-dd">Kullanıcı dostu</dd>
            </div>
            <div>
              <dt class="card-dt">Ekran</dt>
              <dd class="card-dd">7” dokunmatik ekran</dd>
            </div>
          </dl>
        </article>

        <!-- Performans -->
        <article class="card">
          <h3 class="card-title">Performans</h3>
          <dl class="space-y-3">
            <div>
              <dt class="card-dt">Sürme Hızı</dt>
              <dd class="card-dd">2.51 cm/s</dd>
            </div>
            <div>
              <dt class="card-dt">Kesme Süresi</dt>
              <dd class="card-dd">1.5 sn</dd>
            </div>
            <div>
              <dt class="card-dt">İşaretleme Süresi</dt>
              <dd class="card-dd">2 sn</dd>
            </div>
          </dl>
        </article>

        <!-- Güvenlik -->
        <article class="card">
          <h3 class="card-title">Güvenlik</h3>
          <dl class="space-y-3">
            <div>
              <dt class="card-dt">Acil Stop</dt>
              <dd class="card-dd">Acil durumda sistemin tüm elektriğini keser</dd>
            </div>
            <div>
              <dt class="card-dt">Koruma Kapağı</dt>
              <dd class="card-dd">Pleksi koruma kapağı açıkken sistem çalışmaz</dd>
            </div>
          </dl>
        </article>

        <!-- Uygunluk & Kapasite -->
        <article class="card">
          <h3 class="card-title">Uygunluk & Kapasite</h3>
          <dl class="space-y-3">
            <div>
              <dt class="card-dt">Uygun Fermuar Türleri</dt>
              <dd class="card-dd">Kemik, plastik, metal</dd>
            </div>
            <div>
              <dt class="card-dt">Kesim Uzunluğu Aralığı</dt>
              <dd class="card-dd">25–70 cm</dd>
            </div>
            <div>
              <dt class="card-dt">Maksimum Rulo Çapı</dt>
              <dd class="card-dd">30 cm</dd>
            </div>
          </dl>
        </article>
      </div>
    </div>
  </section>
</template>

<style scoped>
.card {
  background: #0f1724;
  border: 1px solid rgba(148, 163, 184, 0.18);
  border-radius: 14px;
  padding: 24px;
  box-shadow: 0 10px 30px rgba(0,0,0,0.25);
}

.card-title {
  font-size: 0.85rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #cbd5e1;
  margin-bottom: 14px;
}

.card-dt {
  font-size: 0.75rem;
  color: #94a3b8;
}

.card-dd {
  font-size: 1rem;
  font-weight: 600;
  color: #f8fafc;
}
</style>