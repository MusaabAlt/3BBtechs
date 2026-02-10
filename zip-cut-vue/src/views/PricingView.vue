<script setup>
import QuoteForm from '../components/forms/QuoteForm.vue'
</script>

<template>
  <div class="pt-20">
    <main class="max-w-7xl mx-auto px-6 py-12">
      <div class="flex flex-col lg:flex-row gap-12">
        <!-- Left Column: Form & Demo -->
        <div class="flex-1 space-y-12">
          <!-- Hero Text -->
          <section>
            <h1 class="text-slate-900 dark:text-white text-4xl md:text-5xl font-bold leading-tight mb-4">
              Industrial Precision.<br />
              <span class="text-primary">Tailored Pricing.</span>
            </h1>
            <p class="text-slate-500 dark:text-slate-400 max-w-xl text-lg">
              Our machines are built to your specific factory throughput requirements. Request a custom quote
              today to see how Zip Cutter optimizes your ROI.
            </p>
          </section>

          <!-- Quote Form Component -->
          <QuoteForm />

          <!-- Calendar Widget Placeholder -->
          <div class="bg-white dark:bg-[#1c1f27] p-8 rounded-xl border border-slate-200 dark:border-[#3b4354]">
            <div class="flex flex-col md:flex-row md:items-center justify-between gap-6">
              <div>
                <h3 class="text-xl font-bold mb-2 text-slate-900 dark:text-white">Book a Live Demo</h3>
                <p class="text-slate-500 dark:text-slate-400">See the machine in action via a 15-min remote tour.</p>
              </div>
              <div class="flex gap-4 items-center">
                <div class="flex flex-col items-center p-3 bg-slate-100 dark:bg-slate-800 rounded-lg min-w-[80px]">
                  <span class="text-xs font-bold uppercase text-primary">Oct</span>
                  <span class="text-2xl font-bold text-slate-900 dark:text-white">24</span>
                </div>
                <div class="flex flex-col items-center p-3 bg-slate-100 dark:bg-slate-800 rounded-lg min-w-[80px]">
                  <span class="text-xs font-bold uppercase text-primary">Oct</span>
                  <span class="text-2xl font-bold text-slate-900 dark:text-white">25</span>
                </div>
                <button
                  class="h-14 px-6 border border-primary text-primary hover:bg-primary hover:text-white font-bold rounded-lg transition-all">
                  View Full Calendar
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Column: Sidebar -->
        <aside class="w-full lg:w-80 flex flex-col gap-8">
          <!-- Process Timeline -->
          <div class="bg-slate-100 dark:bg-[#1c1f27] p-8 rounded-xl border border-slate-200 dark:border-[#3b4354]">
            <h4 class="text-lg font-bold mb-8 text-slate-900 dark:text-white">Our Procurement Process</h4>
            <div class="space-y-8 relative">
              <div class="absolute left-[15px] top-2 bottom-2 w-0.5 bg-slate-300 dark:bg-slate-700"></div>
              <!-- Step 1 -->
              <div class="relative flex gap-4">
                <div
                  class="z-10 w-8 h-8 rounded-full bg-primary flex items-center justify-center text-white text-xs font-bold">
                  1</div>
                <div>
                  <h5 class="font-bold text-sm text-slate-900 dark:text-white">Request Quote</h5>
                  <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">Submit your factory specs and volume
                    needs.</p>
                </div>
              </div>
              <!-- Step 2 -->
              <div class="relative flex gap-4">
                <div
                  class="z-10 w-8 h-8 rounded-full bg-slate-300 dark:bg-slate-700 flex items-center justify-center text-slate-600 dark:text-slate-300 text-xs font-bold">
                  2</div>
                <div>
                  <h5 class="font-bold text-sm text-slate-900 dark:text-white">Consultation</h5>
                  <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">Our engineers review your
                    technical requirements.</p>
                </div>
              </div>
              <!-- Step 3 -->
              <div class="relative flex gap-4">
                <div
                  class="z-10 w-8 h-8 rounded-full bg-slate-300 dark:bg-slate-700 flex items-center justify-center text-slate-600 dark:text-slate-300 text-xs font-bold">
                  3</div>
                <div>
                  <h5 class="font-bold text-sm text-slate-900 dark:text-white">Custom Offer</h5>
                  <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">Receive a formal bid with SLA and
                    warranty terms.</p>
                </div>
              </div>
              <!-- Step 4 -->
              <div class="relative flex gap-4">
                <div
                  class="z-10 w-8 h-8 rounded-full bg-slate-300 dark:bg-slate-700 flex items-center justify-center text-slate-600 dark:text-slate-300 text-xs font-bold">
                  4</div>
                <div>
                  <h5 class="font-bold text-sm text-slate-900 dark:text-white">Delivery</h5>
                  <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">Global shipping and on-site setup
                    within 4 weeks.</p>
                </div>
              </div>
            </div>
          </div>

          <!-- Contact Details -->
          <div class="space-y-4">
            <div
              class="flex items-center gap-4 p-4 rounded-lg bg-white dark:bg-[#1c1f27] border border-slate-200 dark:border-[#3b4354]">
              <div class="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center">
                <span class="material-symbols-outlined text-primary">call</span>
              </div>
              <div>
                <p class="text-xs text-slate-500 dark:text-slate-400">Direct Sales Line</p>
                <p class="font-bold text-slate-900 dark:text-white">+1 (800) 555-ZIP1</p>
              </div>
            </div>
            <div
              class="flex items-center gap-4 p-4 rounded-lg bg-white dark:bg-[#1c1f27] border border-slate-200 dark:border-[#3b4354]">
              <div class="w-10 h-10 rounded-full bg-primary/10 flex items-center justify-center">
                <span class="material-symbols-outlined text-primary">mail</span>
              </div>
              <div>
                <p class="text-xs text-slate-500 dark:text-slate-400">Procurement Email</p>
                <p class="font-bold text-slate-900 dark:text-white">sales@zipcutter.tech</p>
              </div>
            </div>
          </div>

          <!-- Map Placeholder -->
          <div class="w-full aspect-square bg-slate-200 dark:bg-slate-800 rounded-xl overflow-hidden grayscale relative">
            <div class="absolute inset-0 bg-cover bg-center"
              style="background-image: url('https://lh3.googleusercontent.com/aida-public/AB6AXuDQoFqTP8RjrGdbHyEcTIX_uUPu_P9RsKOZo4scP0j7j45U-b1ntwRRGY0P2u5D6UE1X2-aWCF3VA3Hg2Ckq8w6excl1bLEJ-urL9ue6VsZKo36-dQHhx5qN4AGJyOCBdgVxAmFYnFKxdUiX7dP8ZPY3qOJiG7EbzG8n-BaNp2HoSp4sL3cIdVBjVGgZiC_FkCc-3V08kcFR1Uen8D1QfHqSTG-f3-Qk9YId2IPBBNxD54E7x29uY2kKTksY4V6u9sJl6Z4i_I1gHoK')">
            </div>
            <div class="absolute bottom-4 left-4 bg-white dark:bg-[#101622] p-2 rounded shadow-lg">
              <p class="text-[10px] font-bold text-slate-900 dark:text-white">Global HQ: Chicago, IL</p>
            </div>
          </div>
        </aside>
      </div>
    </main>

    <footer class="border-t border-slate-200 dark:border-[#282e39] py-8 mt-12 bg-white dark:bg-background-dark">
      <div class="max-w-7xl mx-auto px-6 flex flex-col md:flex-row justify-between items-center gap-4">
        <p class="text-sm text-slate-500 dark:text-slate-400">© 2024 Zip Cutter Industrial Systems Inc. All
          rights reserved.</p>
        <div class="flex gap-6">
          <a class="text-xs font-bold hover:text-primary transition-colors" href="#">Privacy Policy</a>
          <a class="text-xs font-bold hover:text-primary transition-colors" href="#">Terms of Service</a>
          <a class="text-xs font-bold hover:text-primary transition-colors" href="#">Global Logistics</a>
        </div>
      </div>
    </footer>
  </div>
</template>
