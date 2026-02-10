<script setup>
// SpecsView content updated from V2 source
</script>

<template>
  <div class="pt-20">
    <main class="flex flex-1 flex-col items-center">
      <div class="layout-content-container flex flex-col max-w-[1200px] w-full px-6 lg:px-10 py-12">
        <!-- Hero Section -->
        <section class="mb-16">
          <div class="flex flex-col gap-4">
            <span class="text-primary font-bold tracking-widest uppercase text-sm">Industrial
              Innovation</span>
            <h1
              class="text-slate-900 dark:text-white text-5xl font-black leading-tight tracking-tighter max-w-2xl">
              Zip Cutter: Technical Superiority</h1>
            <p class="text-slate-600 dark:text-[#9da6b9] text-xl font-normal leading-relaxed max-w-3xl">
              Engineering the next generation of high-throughput zipper processing. Designed for modern
              factories requiring precision, speed, and safety.
            </p>
          </div>
        </section>

        <!-- Comparison Matrix -->
        <section class="mb-20 scroll-mt-24" id="comparison">
          <h2
            class="text-slate-900 dark:text-white text-2xl font-bold leading-tight tracking-tight mb-8 flex items-center gap-2">
            <span class="material-symbols-outlined text-primary">analytics</span>
            The Competitive Edge
          </h2>
          <div
            class="overflow-hidden rounded-xl border border-slate-200 dark:border-[#3b4354] bg-white dark:bg-[#111318] shadow-sm overflow-x-auto">
            <table class="w-full text-left border-collapse">
              <thead>
                <tr class="bg-slate-50 dark:bg-[#1c1f27]">
                  <th
                    class="px-6 py-5 text-slate-500 dark:text-slate-400 text-sm font-semibold uppercase tracking-wider border-b border-slate-200 dark:border-[#3b4354]">
                    Metric</th>
                  <th
                    class="px-6 py-5 text-slate-500 dark:text-slate-400 text-sm font-semibold uppercase tracking-wider border-b border-slate-200 dark:border-[#3b4354]">
                    Traditional Machines</th>
                  <th
                    class="px-6 py-5 text-primary text-sm font-bold uppercase tracking-wider border-b border-slate-200 dark:border-[#3b4354] bg-primary/5">
                    Zip Cutter Alpha</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-slate-100 dark:divide-[#3b4354]">
                <tr>
                  <td class="px-6 py-6 text-slate-900 dark:text-white font-medium">Initial Cost</td>
                  <td class="px-6 py-6 text-slate-500 dark:text-[#9da6b9]">High Capital Expenditure</td>
                  <td class="px-6 py-6 bg-primary/5">
                    <span
                      class="inline-flex items-center px-3 py-1 rounded-full bg-emerald-500/10 text-emerald-500 text-xs font-bold uppercase">40%
                      Lower Cost</span>
                  </td>
                </tr>
                <tr>
                  <td class="px-6 py-6 text-slate-900 dark:text-white font-medium">Maintenance</td>
                  <td class="px-6 py-6 text-slate-500 dark:text-[#9da6b9]">Weekly Manual Calibration</td>
                  <td class="px-6 py-6 bg-primary/5">
                    <span
                      class="inline-flex items-center px-3 py-1 rounded-full bg-primary/10 text-primary text-xs font-bold uppercase">Automated
                      / Monthly</span>
                  </td>
                </tr>
                <tr>
                  <td class="px-6 py-6 text-slate-900 dark:text-white font-medium">Setup Time</td>
                  <td class="px-6 py-6 text-slate-500 dark:text-[#9da6b9]">2-3 Days Integration</td>
                  <td class="px-6 py-6 bg-primary/5">
                    <span
                      class="inline-flex items-center px-3 py-1 rounded-full bg-primary/10 text-primary text-xs font-bold uppercase">Plug
                      & Play (2hrs)</span>
                  </td>
                </tr>
                <tr>
                  <td class="px-6 py-6 text-slate-900 dark:text-white font-medium">5-Year ROI</td>
                  <td class="px-6 py-6 text-slate-500 dark:text-[#9da6b9]">Slow Amortization</td>
                  <td class="px-6 py-6 bg-primary/5">
                    <span
                      class="inline-flex items-center px-3 py-1 rounded-full bg-emerald-500/10 text-emerald-500 text-xs font-bold uppercase">Rapid
                      Return</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </section>

        <!-- Features Grid -->
        <section class="mb-20 scroll-mt-24" id="features">
          <h2
            class="text-slate-900 dark:text-white text-2xl font-bold leading-tight tracking-tight mb-8 flex items-center gap-2">
            <span class="material-symbols-outlined text-primary">settings_input_component</span>
            Advanced Features
          </h2>
          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            <!-- Card 1 -->
            <div
              class="group p-8 rounded-xl border border-slate-200 dark:border-[#282e39] bg-white dark:bg-[#111318] hover:border-primary transition-all duration-300 shadow-sm">
              <div
                class="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary mb-6 group-hover:scale-110 transition-transform">
                <span class="material-symbols-outlined">straighten</span>
              </div>
              <h3 class="text-slate-900 dark:text-white text-lg font-bold mb-3">Adjustable Length</h3>
              <p class="text-slate-500 dark:text-[#9da6b9] text-sm leading-relaxed">Precision cutting from
                50mm to 3000mm with digital input and 0.1mm accuracy.</p>
            </div>
            <!-- Card 2 -->
            <div
              class="group p-8 rounded-xl border border-slate-200 dark:border-[#282e39] bg-white dark:bg-[#111318] hover:border-primary transition-all duration-300 shadow-sm">
              <div
                class="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary mb-6 group-hover:scale-110 transition-transform">
                <span class="material-symbols-outlined">health_and_safety</span>
              </div>
              <h3 class="text-slate-900 dark:text-white text-lg font-bold mb-3">Safety Guard</h3>
              <p class="text-slate-500 dark:text-[#9da6b9] text-sm leading-relaxed">Integrated light
                curtain sensors and physical barriers for maximum operator protection.</p>
            </div>
            <!-- Card 3 -->
            <div
              class="group p-8 rounded-xl border border-slate-200 dark:border-[#282e39] bg-white dark:bg-[#111318] hover:border-primary transition-all duration-300 shadow-sm">
              <div
                class="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary mb-6 group-hover:scale-110 transition-transform">
                <span class="material-symbols-outlined">grid_view</span>
              </div>
              <h3 class="text-slate-900 dark:text-white text-lg font-bold mb-3">Compact Footprint</h3>
              <p class="text-slate-500 dark:text-[#9da6b9] text-sm leading-relaxed">Space-optimized design
                suitable for modular factory configurations and small work cells.</p>
            </div>
            <!-- Card 4 -->
            <div
              class="group p-8 rounded-xl border border-slate-200 dark:border-[#282e39] bg-white dark:bg-[#111318] hover:border-primary transition-all duration-300 shadow-sm">
              <div
                class="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary mb-6 group-hover:scale-110 transition-transform">
                <span class="material-symbols-outlined">bolt</span>
              </div>
              <h3 class="text-slate-900 dark:text-white text-lg font-bold mb-3">Energy Efficient</h3>
              <p class="text-slate-500 dark:text-[#9da6b9] text-sm leading-relaxed">Smart power management
                reducing consumption by 30% during idle states.</p>
            </div>
            <!-- Card 5 -->
            <div
              class="group p-8 rounded-xl border border-slate-200 dark:border-[#282e39] bg-white dark:bg-[#111318] hover:border-primary transition-all duration-300 shadow-sm">
              <div
                class="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary mb-6 group-hover:scale-110 transition-transform">
                <span class="material-symbols-outlined">layers</span>
              </div>
              <h3 class="text-slate-900 dark:text-white text-lg font-bold mb-3">Multi-Material</h3>
              <p class="text-slate-500 dark:text-[#9da6b9] text-sm leading-relaxed">Universal blade system
                compatible with Nylon, Plastic, and High-Grade Metal zippers.</p>
            </div>
            <!-- Card 6 -->
            <div
              class="group p-8 rounded-xl border border-slate-200 dark:border-[#282e39] bg-white dark:bg-[#111318] hover:border-primary transition-all duration-300 shadow-sm">
              <div
                class="w-12 h-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary mb-6 group-hover:scale-110 transition-transform">
                <span class="material-symbols-outlined">cloud_sync</span>
              </div>
              <h3 class="text-slate-900 dark:text-white text-lg font-bold mb-3">Cloud Connectivity</h3>
              <p class="text-slate-500 dark:text-[#9da6b9] text-sm leading-relaxed">Real-time production
                monitoring and remote diagnostics via secure IoT bridge.</p>
            </div>
          </div>
        </section>

        <!-- Technical Specs -->
        <section
          class="mb-20 scroll-mt-24 p-8 lg:p-12 bg-slate-100 dark:bg-[#161a23] rounded-2xl border border-slate-200 dark:border-[#282e39]"
          id="specs">
          <div class="flex flex-col lg:flex-row gap-12 items-start">
            <div class="flex-1 w-full">
              <h2 class="text-slate-900 dark:text-white text-3xl font-black mb-6 uppercase tracking-tight">
                Technical Specifications</h2>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-x-12 gap-y-6">
                <div class="border-b border-slate-300 dark:border-slate-700 pb-2">
                  <p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest mb-1">
                    Power Input</p>
                  <p class="text-lg font-medium text-slate-800 dark:text-slate-100">220V / 50-60Hz (Single
                    Phase)</p>
                </div>
                <div class="border-b border-slate-300 dark:border-slate-700 pb-2">
                  <p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest mb-1">
                    Dimensions</p>
                  <p class="text-lg font-medium text-slate-800 dark:text-slate-100">850 x 600 x 420 mm</p>
                </div>
                <div class="border-b border-slate-300 dark:border-slate-700 pb-2">
                  <p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest mb-1">
                    Gross Weight</p>
                  <p class="text-lg font-medium text-slate-800 dark:text-slate-100">42.5 kg (Benchtop Mount)
                  </p>
                </div>
                <div class="border-b border-slate-300 dark:border-slate-700 pb-2">
                  <p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest mb-1">
                    Cutting Speed</p>
                  <p class="text-lg font-medium text-slate-800 dark:text-slate-100">Up to 120 pieces/minute
                  </p>
                </div>
                <div class="border-b border-slate-300 dark:border-slate-700 pb-2">
                  <p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest mb-1">
                    Interface</p>
                  <p class="text-lg font-medium text-slate-800 dark:text-slate-100">7" Industrial Touch Panel
                  </p>
                </div>
                <div class="border-b border-slate-300 dark:border-slate-700 pb-2">
                  <p class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-widest mb-1">
                    Material Feed</p>
                  <p class="text-lg font-medium text-slate-800 dark:text-slate-100">Automatic Servo-Driven</p>
                </div>
              </div>
            </div>
            <div class="w-full lg:w-80 flex flex-col gap-4">
              <div class="bg-primary/10 p-6 rounded-xl border border-primary/20">
                <h4 class="font-bold text-primary mb-2">Need a Custom Quote?</h4>
                <p class="text-sm text-slate-600 dark:text-slate-400 mb-6">Our engineers can customize the
                  Alpha model for your specific line requirements.</p>
                <button
                  class="w-full bg-primary text-white font-bold py-3 rounded-lg hover:bg-blue-700 transition-all flex items-center justify-center gap-2">
                  <span class="material-symbols-outlined text-sm">download</span>
                  Download PDF Brochure
                </button>
              </div>
              <div class="flex flex-col gap-2">
                <p class="text-xs text-slate-500 font-medium">LATEST UPDATE: VER 2.4.1</p>
                <div class="flex items-center gap-2 text-emerald-500 text-sm font-semibold">
                  <span class="material-symbols-outlined text-sm">verified</span>
                  CE Certified & RoHS Compliant
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- Footer / CTA -->
        <footer class="border-t border-slate-200 dark:border-[#282e39] pt-12 pb-20 text-center">
          <h2 class="text-3xl font-bold mb-4">Ready to upgrade your production?</h2>
          <p class="text-slate-500 dark:text-slate-400 mb-8 max-w-xl mx-auto">Join over 150 factories globally
            that have increased throughput by 25% with the Zip Cutter.</p>
          <div class="flex flex-wrap justify-center gap-4">
            <button
              class="bg-primary hover:bg-blue-700 text-white font-bold py-4 px-10 rounded-lg transition-all shadow-lg shadow-primary/25">
              Contact Sales Representative
            </button>
            <button
              class="bg-transparent border-2 border-slate-300 dark:border-slate-700 hover:border-primary text-slate-900 dark:text-white font-bold py-4 px-10 rounded-lg transition-all">
              View Case Studies
            </button>
          </div>
        </footer>
      </div>
    </main>
  </div>
</template>
