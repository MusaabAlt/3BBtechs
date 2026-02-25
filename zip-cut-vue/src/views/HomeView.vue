<script setup>
// HomeView content updated from V2 source
</script>

<template>
  <div class="pt-20">
    <!-- Hero Section -->
    <section class="relative py-20 lg:py-32 overflow-hidden" id="product">
      <div class="max-w-7xl mx-auto px-6 lg:px-10">
        <div class="grid lg:grid-cols-12 gap-12 items-center">
          <div class="lg:col-span-7">
            <div
              class="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-primary/10 border border-primary/20 text-primary text-xs font-bold uppercase tracking-wider mb-6">
              <span class="relative flex h-2 w-2">
                <span
                  class="animate-ping absolute inline-flex h-full w-full rounded-full bg-primary opacity-75"></span>
                <span class="relative inline-flex rounded-full h-2 w-2 bg-primary"></span>
              </span>
              New: Industrial Series v4.2
            </div>
            <h1 class="text-5xl lg:text-7xl font-bold leading-[1.1] mb-8 tracking-tight">
              Cut 20m zipper rolls into 40–50cm pieces — <span class="text-primary">faster, cleaner,
                cheaper.</span>
            </h1>
            <p class="text-lg text-slate-500 dark:text-slate-400 max-w-2xl mb-10 leading-relaxed">
              Revolutionize your factory floor with the world's most efficient industrial zipper cutter.
              Precision engineering designed for high-volume manufacturing environments.
            </p>
            <div class="flex flex-col sm:flex-row gap-4">
              <router-link to="/pricing"
                class="bg-primary text-white px-8 py-4 rounded-xl text-lg font-bold hover:scale-[1.02] transition-transform flex items-center justify-center">
                Get Started Today
              </router-link>
              <button
                class="border border-slate-300 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 px-8 py-4 rounded-xl text-lg font-bold transition-colors">
                Watch Demo
              </button>
            </div>
          </div>
          <div class="lg:col-span-5 relative">
            <div
              class="relative z-10 rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-800 bg-slate-100 dark:bg-slate-900 aspect-square shadow-2xl">
              <img class="w-full h-full object-cover opacity-80"
                alt="Modern 3D render of an industrial zipper cutting machine"
                src="https://lh3.googleusercontent.com/aida-public/AB6AXuASvDMKymNRUkFTfCi3ttiE5qrKMywldoEprO__zaiBni9-Ah12Nstjr2YzFqba87hmPEFaZlEDOPU3sEXnROfQLPrxAQ9sBqBYxtkWVL-e7WGOgPxuHLY1NgVL-iVoquKG6xt2D2ZFwbj7dZM2wt0elTHy9_8fpGC8SjAiBk0eUUJ5c2jcpZbF3VNJX1tiLSFtqYSCeCWbpv3X7LKrhxdb5mZcHUvR9he57UN62JgSEVVAR1M0LOeCZpWMdgEn0FD5QNm0UdkNUZjl" />
              <div class="absolute inset-0 bg-gradient-to-t from-background-dark/80 to-transparent"></div>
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
              <h3 class="font-bold text-lg">Factory-grade</h3>
              <p class="text-sm text-slate-500 dark:text-slate-400">Built for 24/7 heavy operation</p>
            </div>
          </div>
          <div class="p-8 flex items-center gap-5">
            <div class="size-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary">
              <span class="material-symbols-outlined text-3xl">savings</span>
            </div>
            <div>
              <h3 class="font-bold text-lg">Lower cost</h3>
              <p class="text-sm text-slate-500 dark:text-slate-400">Payback in less than 6 months</p>
            </div>
          </div>
          <div class="p-8 flex items-center gap-5">
            <div class="size-12 rounded-lg bg-primary/10 flex items-center justify-center text-primary">
              <span class="material-symbols-outlined text-3xl">build_circle</span>
            </div>
            <div>
              <h3 class="font-bold text-lg">Easy maintenance</h3>
              <p class="text-sm text-slate-500 dark:text-slate-400">Tool-less blade replacements</p>
            </div>
          </div>
        </div>
        <div
          class="grid grid-cols-1 md:grid-cols-3 gap-6 p-8 lg:p-10 border-t border-slate-200 dark:border-slate-800">
          <div
            class="bg-slate-50 dark:bg-slate-900/50 p-8 rounded-2xl border border-slate-200 dark:border-slate-800">
            <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-2 uppercase tracking-wide">
              Cutting Speed</p>
            <div class="flex items-end gap-3">
              <h4 class="text-4xl font-bold">2.5s/unit</h4>
              <span class="text-emerald-500 font-bold mb-1 flex items-center text-sm">
                <span class="material-symbols-outlined text-sm">trending_up</span> +45%
              </span>
            </div>
          </div>
          <div
            class="bg-slate-50 dark:bg-slate-900/50 p-8 rounded-2xl border border-slate-200 dark:border-slate-800">
            <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-2 uppercase tracking-wide">
              Accuracy</p>
            <div class="flex items-end gap-3">
              <h4 class="text-4xl font-bold">+/- 0.1mm</h4>
              <span class="text-emerald-500 font-bold mb-1 flex items-center text-sm">
                <span class="material-symbols-outlined text-sm">verified</span> Perfect
              </span>
            </div>
          </div>
          <div
            class="bg-slate-50 dark:bg-slate-900/50 p-8 rounded-2xl border border-slate-200 dark:border-slate-800">
            <p class="text-slate-500 dark:text-slate-400 text-sm font-medium mb-2 uppercase tracking-wide">
              Setup Time</p>
            <div class="flex items-end gap-3">
              <h4 class="text-4xl font-bold">&lt; 5 mins</h4>
              <span class="text-orange-500 font-bold mb-1 flex items-center text-sm">
                <span class="material-symbols-outlined text-sm">trending_down</span> -80%
              </span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Problem vs Solution -->
    <section class="py-24" id="specs">
      <div class="max-w-7xl mx-auto px-6 lg:px-10">
        <div class="text-center mb-20">
          <h2 class="text-4xl font-bold mb-4">Manual Struggle vs. The Zip Cutter Solution</h2>
          <p class="text-slate-500 dark:text-slate-400 max-w-2xl mx-auto">See how we transform your production
            bottlenecks into profit centers.</p>
        </div>
        <div
          class="grid md:grid-cols-2 gap-px bg-slate-200 dark:bg-slate-800 rounded-3xl overflow-hidden border border-slate-200 dark:border-slate-800 shadow-2xl">
          <!-- Manual Side -->
          <div class="bg-white dark:bg-slate-900 p-10 lg:p-16">
            <div class="flex items-center gap-3 text-red-500 font-bold mb-8">
              <span class="material-symbols-outlined">error</span>
              MANUAL PROCESS
            </div>
            <ul class="space-y-8">
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-red-500 shrink-0">close</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Human Fatigue</h4>
                  <p class="text-slate-500 dark:text-slate-400">Accuracy drops by 30% after just 4
                    hours of manual cutting work.</p>
                </div>
              </li>
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-red-500 shrink-0">close</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">High Material Waste</h4>
                  <p class="text-slate-500 dark:text-slate-400">Manual measuring leads to an average
                    of 8% material loss per roll.</p>
                </div>
              </li>
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-red-500 shrink-0">close</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Safety Risks</h4>
                  <p class="text-slate-500 dark:text-slate-400">Exposed blades and repetitive strain
                    injuries are common factory hazards.</p>
                </div>
              </li>
            </ul>
          </div>
          <!-- Zip Cutter Side -->
          <div class="bg-slate-50 dark:bg-[#0c111d] p-10 lg:p-16">
            <div class="flex items-center gap-3 text-primary font-bold mb-8">
              <span class="material-symbols-outlined">check_circle</span>
              ZIP CUTTER SYSTEM
            </div>
            <ul class="space-y-8">
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-primary shrink-0">done_all</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Consistent Precision</h4>
                  <p class="text-slate-500 dark:text-slate-400">Robotic laser-guided cutting ensures
                    every piece is identical to the millimeter.</p>
                </div>
              </li>
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-primary shrink-0">done_all</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Zero Waste Algorithms</h4>
                  <p class="text-slate-500 dark:text-slate-400">Our software calculates the optimal
                    cut points to use 99.9% of every roll.</p>
                </div>
              </li>
              <li class="flex gap-4">
                <span class="material-symbols-outlined text-primary shrink-0">done_all</span>
                <div>
                  <h4 class="font-bold text-lg mb-1">Fully Enclosed Safety</h4>
                  <p class="text-slate-500 dark:text-slate-400">Automated guards and emergency stops
                    exceed all international safety standards.</p>
                </div>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </section>

    <!-- How It Works Timeline -->
    <section class="py-24 bg-white dark:bg-[#0c111d]" id="how-it-works">
      <div class="max-w-7xl mx-auto px-6 lg:px-10">
        <div class="flex flex-col md:flex-row md:items-end justify-between mb-20 gap-6">
          <div>
            <h2 class="text-4xl font-bold mb-4">4 Steps to Efficiency</h2>
            <p class="text-slate-500 dark:text-slate-400 max-w-xl">From box to batch in minutes. Our
              interface is designed for operators of all skill levels.</p>
          </div>
          <router-link to="/specs" class="flex items-center gap-2 text-primary font-bold">
            Learn more about the technology <span class="material-symbols-outlined">arrow_forward</span>
          </router-link>
        </div>
        <div class="grid md:grid-cols-4 gap-8 relative">
          <!-- Connector Line (Desktop) -->
          <div class="hidden md:block absolute top-12 left-0 w-full h-px bg-slate-200 dark:bg-slate-800 -z-0">
          </div>
          <div class="relative z-10">
            <div
              class="size-24 rounded-2xl bg-white dark:bg-slate-900 border-4 border-slate-50 dark:border-[#0c111d] flex items-center justify-center text-primary shadow-xl mb-6">
              <span class="material-symbols-outlined text-4xl">inventory_2</span>
            </div>
            <h3 class="font-bold text-xl mb-3">01. Load Roll</h3>
            <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">Place the 20m zipper roll
              onto the universal spindle tensioner.</p>
          </div>
          <div class="relative z-10">
            <div
              class="size-24 rounded-2xl bg-white dark:bg-slate-900 border-4 border-slate-50 dark:border-[#0c111d] flex items-center justify-center text-primary shadow-xl mb-6">
              <span class="material-symbols-outlined text-4xl">settings_input_component</span>
            </div>
            <h3 class="font-bold text-xl mb-3">02. Configure</h3>
            <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">Input length (40-50cm) and
              quantity via the intuitive touch panel.</p>
          </div>
          <div class="relative z-10">
            <div
              class="size-24 rounded-2xl bg-white dark:bg-slate-900 border-4 border-slate-50 dark:border-[#0c111d] flex items-center justify-center text-primary shadow-xl mb-6">
              <span class="material-symbols-outlined text-4xl">precision_manufacturing</span>
            </div>
            <h3 class="font-bold text-xl mb-3">03. Auto-Cut</h3>
            <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">The Zip Cutter processes
              the entire roll with zero manual intervention.</p>
          </div>
          <div class="relative z-10">
            <div
              class="size-24 rounded-2xl bg-white dark:bg-slate-900 border-4 border-slate-50 dark:border-[#0c111d] flex items-center justify-center text-primary shadow-xl mb-6">
              <span class="material-symbols-outlined text-4xl">check_circle</span>
            </div>
            <h3 class="font-bold text-xl mb-3">04. Collect</h3>
            <p class="text-slate-500 dark:text-slate-400 text-sm leading-relaxed">Gather perfectly cut
              pieces from the anti-static collection bin.</p>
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
          <h2 class="text-4xl lg:text-5xl font-bold mb-6 relative z-10">Ready to double your throughput?</h2>
          <p class="text-white/80 text-lg max-w-2xl mx-auto mb-10 relative z-10">
            Join over 450 factories worldwide that have upgraded their production lines with the Zip Cutter
            industrial system.
          </p>
          <div class="flex flex-col sm:flex-row justify-center gap-4 relative z-10">
            <router-link to="/pricing"
              class="bg-white text-primary px-10 py-4 rounded-xl font-bold text-lg hover:bg-slate-100 transition-colors flex items-center justify-center">
              Request Custom Quote
            </router-link>
            <button
              class="bg-primary/20 border border-white/30 backdrop-blur-sm px-10 py-4 rounded-xl font-bold text-lg hover:bg-white/10 transition-colors">
              Talk to an Engineer
            </button>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
