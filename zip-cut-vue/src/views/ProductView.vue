<script setup>
import QuoteForm from '../components/forms/QuoteForm.vue'
</script>

<template>
  <div class="pt-20">
    <main class="max-w-7xl mx-auto px-6 py-12">
      <div class="flex flex-col lg:flex-row gap-12">
        <!-- Main Content Area -->
        <div class="flex-1 space-y-20">
          <!-- Hero Section -->
          <section class="space-y-8" id="overview">
            <div class="relative w-full aspect-[21/9] rounded-xl overflow-hidden group">
              <div class="absolute inset-0 bg-gradient-to-t from-background-dark/80 to-transparent z-10">
              </div>
              <img alt="Zip Cutter X-1 Hero"
                class="w-full h-full object-cover transition-transform duration-700 group-hover:scale-105"
                src="https://lh3.googleusercontent.com/aida-public/AB6AXuDYkNGs3e_U6CgWp-oTvt1-_-7IqMlNB8dZLoN0w2hoFTazZD7NjljLC1pgGDaJzrPtYBoO9em2PYnTYzEVOr98Nw6nDXRI0OlZxhbW0u1we7D06oQfP-AThBbeA_CHt_BVPADgEp0XpIr_jEch2IDr4tdL9gH1R3azue4qihRjH2vJfEgrN746EehW6UcegiOMUVublyHSeM602t_Vd4w5AXpIbtIlqpjFNAuxwHf8nmpicFPHi1PGLQXyTQBIY1BWdDAoPDabovsG" />
              <div class="absolute bottom-8 left-8 z-20 max-w-2xl">
                <span
                  class="bg-primary px-3 py-1 rounded text-xs font-bold text-white uppercase tracking-widest">Industrial Series</span>
                <h2 class="text-4xl md:text-5xl font-black text-white mt-4 leading-tight">Precision at Scale: The X-1</h2>
                <p class="text-slate-300 mt-4 text-lg">Engineered for high-output environments, the X-1
                  delivers micron-perfect cuts on heavy-duty industrial zippers with 0.01% error margin.
                </p>
              </div>
            </div>
          </section>

          <!-- Built for Factories Section -->
          <section class="space-y-8" id="build">
            <div class="flex flex-col gap-2">
              <h3 class="text-3xl font-bold border-l-4 border-primary pl-6">Built for Factories</h3>
              <p class="text-slate-500 dark:text-slate-400 pl-7">Industrial-grade components designed for 24/7
                operation.</p>
            </div>
            <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              <div
                class="group relative aspect-square rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-800">
                <img alt="Control Unit"
                  class="w-full h-full object-cover opacity-80 group-hover:opacity-100 transition-opacity"
                  src="https://lh3.googleusercontent.com/aida-public/AB6AXuAaXkpXlk1kgKsBSMW9IGLSibPNdERlbkhJ-t2q0C-ipmCHcTC5uV71qhb0WamJGyItniJ3FVgy0QtceD3nggXkCCUH78veRC60Qt2wevkuHajxxtJ_pS1UexceictVc2qeoHIKFvOfrAZgCLmgW1FdmZ73HWvI46wyub3TnF8AIkTYlo7KNHgUcbVMmQclkyibdSzWtCvG-Yo9hvAuO1-YlkNXhyJgERdHGF0T9GXvmfCXa-Ca7IqWXESI0v8xXKl2KNtuPSn-gDDE" />
                <div
                  class="absolute inset-0 flex flex-col justify-end p-6 bg-gradient-to-t from-black/60 to-transparent">
                  <h4 class="text-white font-bold">Smart Interface</h4>
                  <p class="text-xs text-white/70">OLED Touch Control Panel</p>
                </div>
              </div>
              <div
                class="group relative aspect-square rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-800">
                <img alt="Cutting Blades"
                  class="w-full h-full object-cover opacity-80 group-hover:opacity-100 transition-opacity"
                  src="https://lh3.googleusercontent.com/aida-public/AB6AXuDsLT1I1N-8Sw8Rpbd-gGIyg6icGCNqNpt4QxEyVRx6q39k0W0QQnfBkiwUcJH1CGH0_kRDi9k3RRgK9AEj4yP230ZmHxAW2YhEtmGdD2Gi1sIp6vnzs8vGYUq3WKqN7yTMkmm0Ol6v-_p6qLZ5-QdW__lFnsk6xcxHlGnZEjweofoCq5qS76SfMz6zl4lU137_NeBMbTUPNkXxloiTMavCe0oXIWI5jOfLCs2KPG_hkxVoCJ3jprVmUj4iD4PfIzCuYvbKxIzCWb1U" />
                <div
                  class="absolute inset-0 flex flex-col justify-end p-6 bg-gradient-to-t from-black/60 to-transparent">
                  <h4 class="text-white font-bold">Titanium Blades</h4>
                  <p class="text-xs text-white/70">Self-Sharpening Mechanism</p>
                </div>
              </div>
              <div
                class="group relative aspect-square rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-800">
                <img alt="Motor System"
                  class="w-full h-full object-cover opacity-80 group-hover:opacity-100 transition-opacity"
                  src="https://lh3.googleusercontent.com/aida-public/AB6AXuBCe7t_RQkuAJGIgxxhj5IYxQUMG2WxQUPMxEa4Yt8FbDPK1--iPt7_m-7HzzDkniRWpLac3NzXSI9CFATS5nsScsKlv1CuN5DmzHC4uM2Qkp3gR00T4xuJIbtfZEDqvBDPJD5lBvwMe7YBRKu-aQHVYjS-W_ebeNYceJEIfFl0-sQcjDDUo7vc1jb0nsMuzWwuNn8oBZK9sZShKTne6yi5gg0JLJ7fcV5Z8nCBccjQM_GyBja_9oGQvw2l0WfV7mkNYKTfLybsRtue" />
                <div
                  class="absolute inset-0 flex flex-col justify-end p-6 bg-gradient-to-t from-black/60 to-transparent">
                  <h4 class="text-white font-bold">Brushless Drive</h4>
                  <p class="text-xs text-white/70">Low-Noise Industrial Motor</p>
                </div>
              </div>
            </div>
          </section>

          <!-- Use Cases Section -->
          <section class="space-y-8" id="use-cases">
            <div class="flex flex-col gap-2">
              <h3 class="text-3xl font-bold border-l-4 border-primary pl-6">Material Versatility</h3>
              <p class="text-slate-500 dark:text-slate-400 pl-7">A single machine for every type of industrial
                zipper assembly.</p>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div
                class="p-8 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-primary transition-all group">
                <span
                  class="material-symbols-outlined text-4xl text-primary mb-4 group-hover:scale-110 transition-transform block">settings_input_component</span>
                <h4 class="text-xl font-bold mb-2">Heavy-Duty Metal</h4>
                <p class="text-sm text-slate-500 dark:text-slate-400">Brass, steel, and aluminum zippers.
                  Specialized torque settings prevent snagging or deformation during high-speed cutting.
                </p>
              </div>
              <div
                class="p-8 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-primary transition-all group">
                <span
                  class="material-symbols-outlined text-4xl text-primary mb-4 group-hover:scale-110 transition-transform block">water_drop</span>
                <h4 class="text-xl font-bold mb-2">Polymer & Waterproof</h4>
                <p class="text-sm text-slate-500 dark:text-slate-400">Coated nylon and plastic zippers.
                  Cold-cut technology ensures zero thermal melting or seal compromise.</p>
              </div>
              <div
                class="p-8 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-primary transition-all group">
                <span
                  class="material-symbols-outlined text-4xl text-primary mb-4 group-hover:scale-110 transition-transform block">architecture</span>
                <h4 class="text-xl font-bold mb-2">Concealed & Invisible</h4>
                <p class="text-sm text-slate-500 dark:text-slate-400">Micro-zippers for high-end apparel.
                  Precision sensors align the cut exactly between teeth every time.</p>
              </div>
              <div
                class="p-8 rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 hover:border-primary transition-all group">
                <span
                  class="material-symbols-outlined text-4xl text-primary mb-4 group-hover:scale-110 transition-transform block">inventory_2</span>
                <h4 class="text-xl font-bold mb-2">Bulk Rolls</h4>
                <p class="text-sm text-slate-500 dark:text-slate-400">Continuous feed support for infinite
                  roll lengths with automatic counting and batching controls.</p>
              </div>
            </div>
          </section>

          <!-- Safety & Compliance -->
          <section class="bg-primary/5 dark:bg-primary/10 rounded-2xl p-10 border border-primary/20" id="safety">
            <div class="flex flex-col lg:flex-row gap-12 items-center">
              <div class="flex-1 space-y-6">
                <div class="flex items-center gap-3">
                  <span class="material-symbols-outlined text-primary text-3xl">verified_user</span>
                  <h3 class="text-2xl font-bold">Safety & Compliance</h3>
                </div>
                <p class="text-slate-600 dark:text-slate-400 leading-relaxed">
                  The X-1 is fully OSHA and CE certified. It features dual-redundancy emergency stops,
                  optical light curtains to prevent operation if hands are near the blade area, and an
                  integrated dust extraction system.
                </p>
                <div class="flex flex-wrap gap-4">
                  <div
                    class="flex items-center gap-2 px-3 py-1.5 bg-background-light dark:bg-background-dark rounded border border-slate-200 dark:border-slate-700">
                    <span class="material-symbols-outlined text-sm text-green-500">check_circle</span>
                    <span class="text-xs font-bold uppercase tracking-wider">CE Certified</span>
                  </div>
                  <div
                    class="flex items-center gap-2 px-3 py-1.5 bg-background-light dark:bg-background-dark rounded border border-slate-200 dark:border-slate-700">
                    <span class="material-symbols-outlined text-sm text-green-500">check_circle</span>
                    <span class="text-xs font-bold uppercase tracking-wider">OSHA Compliant</span>
                  </div>
                  <div
                    class="flex items-center gap-2 px-3 py-1.5 bg-background-light dark:bg-background-dark rounded border border-slate-200 dark:border-slate-700">
                    <span class="material-symbols-outlined text-sm text-green-500">check_circle</span>
                    <span class="text-xs font-bold uppercase tracking-wider">ISO 9001</span>
                  </div>
                </div>
              </div>
              <div class="lg:w-1/3 text-center p-6 border-2 border-dashed border-primary/30 rounded-xl">
                <span class="material-symbols-outlined text-6xl text-primary/40 mb-4">gavel</span>
                <p class="text-sm italic text-slate-500">Legal-ready compliance documentation provided with
                  every unit shipment.</p>
              </div>
            </div>
          </section>
        </div>

        <!-- Sticky Sidebar -->
        <aside class="w-full lg:w-[400px]">
          <div class="sticky top-24 space-y-6">
            <QuoteForm />

            <div
              class="bg-background-light dark:bg-slate-800/50 border border-slate-200 dark:border-slate-800 rounded-xl p-6 space-y-4">
              <h5 class="font-bold text-sm uppercase tracking-widest text-slate-500">Technical Specs</h5>
              <ul class="space-y-3 text-slate-900 dark:text-white">
                <li class="flex justify-between items-center text-sm">
                  <span class="text-slate-500">Max Speed</span>
                  <span class="font-semibold">2,400 cuts/hr</span>
                </li>
                <li class="flex justify-between items-center text-sm">
                  <span class="text-slate-500">Accuracy</span>
                  <span class="font-semibold">±0.05mm</span>
                </li>
                <li class="flex justify-between items-center text-sm">
                  <span class="text-slate-500">Voltage</span>
                  <span class="font-semibold">220V / 3-Phase</span>
                </li>
                <li class="flex justify-between items-center text-sm">
                  <span class="text-slate-500">Dimensions</span>
                  <span class="font-semibold">1.2m x 0.8m x 1.5m</span>
                </li>
              </ul>
            </div>
          </div>
        </aside>
      </div>
    </main>
  </div>
</template>
