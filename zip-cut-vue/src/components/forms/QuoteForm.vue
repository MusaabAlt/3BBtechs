<script setup>
import { reactive } from 'vue'

const form = reactive({
  companyName: '',
  location: '',
  volume: 'Select monthly volume',
  email: '',
  requirements: ''
})

const submitForm = () => {
  console.log('Form submitted:', form)
  alert('Thank you! Your quote request has been received.')
}
</script>

<template>
  <div class="bg-white dark:bg-[#1c1f27] p-8 rounded-xl border border-slate-200 dark:border-[#3b4354] shadow-xl">
    <div class="flex items-center gap-2 mb-6 text-slate-900 dark:text-white">
      <span class="material-symbols-outlined text-primary">description</span>
      <h3 class="text-xl font-bold">Request Your Custom Quote</h3>
    </div>
    <form @submit.prevent="submitForm" class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <div class="flex flex-col gap-2">
        <label class="text-sm font-semibold opacity-80 text-slate-900 dark:text-white">Company Name</label>
        <input v-model="form.companyName"
          class="w-full h-12 rounded-lg border border-slate-200 dark:border-[#3b4354] bg-slate-50 dark:bg-[#101622] px-4 focus:ring-2 focus:ring-primary outline-none transition-all text-slate-900 dark:text-white"
          placeholder="Enter company name" type="text" />
      </div>
      <div class="flex flex-col gap-2">
        <label class="text-sm font-semibold opacity-80 text-slate-900 dark:text-white">Location</label>
        <input v-model="form.location"
          class="w-full h-12 rounded-lg border border-slate-200 dark:border-[#3b4354] bg-slate-50 dark:bg-[#101622] px-4 focus:ring-2 focus:ring-primary outline-none transition-all text-slate-900 dark:text-white"
          placeholder="e.g. Chicago, IL" type="text" />
      </div>
      <div class="flex flex-col gap-2">
        <label class="text-sm font-semibold opacity-80 text-slate-900 dark:text-white">Production Volume</label>
        <select v-model="form.volume"
          class="w-full h-12 rounded-lg border border-slate-200 dark:border-[#3b4354] bg-slate-50 dark:bg-[#101622] px-4 focus:ring-2 focus:ring-primary outline-none transition-all appearance-none text-slate-900 dark:text-white">
          <option>Select monthly volume</option>
          <option>&lt; 10,000 units/mo</option>
          <option>10,000 - 50,000 units/mo</option>
          <option>50,000+ units/mo</option>
        </select>
      </div>
      <div class="flex flex-col gap-2">
        <label class="text-sm font-semibold opacity-80 text-slate-900 dark:text-white">Contact Email</label>
        <input v-model="form.email"
          class="w-full h-12 rounded-lg border border-slate-200 dark:border-[#3b4354] bg-slate-50 dark:bg-[#101622] px-4 focus:ring-2 focus:ring-primary outline-none transition-all text-slate-900 dark:text-white"
          placeholder="work@company.com" type="email" />
      </div>
      <div class="flex flex-col gap-2 md:col-span-2">
        <label class="text-sm font-semibold opacity-80 text-slate-900 dark:text-white">Specific Requirements</label>
        <textarea v-model="form.requirements"
          class="w-full rounded-lg border border-slate-200 dark:border-[#3b4354] bg-slate-50 dark:bg-[#101622] p-4 focus:ring-2 focus:ring-primary outline-none transition-all text-slate-900 dark:text-white"
          placeholder="Tell us about your current manufacturing setup..." rows="4"></textarea>
      </div>
      <div class="md:col-span-2">
        <button type="submit"
          class="w-full bg-primary hover:bg-blue-700 text-white font-bold py-4 rounded-lg flex items-center justify-center gap-2 transition-all shadow-lg shadow-primary/20">
          Submit Quote Request
          <span class="material-symbols-outlined">arrow_forward</span>
        </button>
      </div>
    </form>
  </div>
</template>
