<script setup lang="ts">
// The card renderer cannot resolve the variable behind Tailwind's border
// utilities, so the borders are written out.
defineProps<{
  title: string;
  description?: string;
  siteName?: string;
  repoUrl?: string;
  section?: string;
}>();
</script>

<template>
  <div
    class="w-full h-full flex flex-col justify-between p-16 bg-[#09090b] text-white font-sans relative"
    style="border: 1px solid #27272a"
  >
    <!-- Top-left border accent -->
    <div class="absolute top-0 left-0 w-full h-[6px] bg-[#7c3aed]" />

    <!-- Top Row: Logo / Identity & Section -->
    <div class="flex items-center justify-between w-full">
      <div class="flex items-center gap-3">
        <!-- Branded D monogram logo -->
        <svg
          viewBox="0 0 32 32"
          width="32"
          height="32"
          fill="none"
          class="text-[#8b5cf6]"
        >
          <rect
            x="3"
            y="3"
            width="26"
            height="26"
            rx="4"
            fill="none"
            stroke="currentColor"
            stroke-width="2.5"
          />
          <path d="M10 21V11h5a5 5 0 0 1 0 10z" fill="currentColor" />
        </svg>
        <span
          class="text-xl font-bold font-mono tracking-wider text-[#a78bfa]"
          >{{ siteName || "Docs" }}</span
        >
      </div>

      <!-- Eyebrow/Section metadata tag -->
      <div
        v-if="section"
        class="px-3 py-1 bg-[#1f1f23] rounded flex items-center justify-center"
        style="border: 1px solid #27272a"
      >
        <span
          class="text-xs font-mono uppercase tracking-widest text-[#a1a1aa]"
          >{{ section }}</span
        >
      </div>
    </div>

    <!-- Central Content Area -->
    <div class="flex flex-col justify-center gap-4 my-auto w-full">
      <h1
        class="text-5xl font-bold tracking-tight text-white leading-tight font-sans"
      >
        {{ title }}
      </h1>
      <p
        v-if="description"
        class="text-xl text-[#a1a1aa] leading-relaxed max-w-[800px]"
      >
        {{ description }}
      </p>
    </div>

    <!-- Bottom Row: Repo URL and Docyard signature -->
    <div
      class="flex items-center justify-between w-full pt-6"
      style="border-top: 1px solid #1f1f23"
    >
      <div v-if="repoUrl" class="flex items-center gap-2">
        <span class="text-sm font-mono text-[#a1a1aa]">{{ repoUrl }}</span>
      </div>
      <div v-else />
      <div class="flex items-center gap-2">
        <span class="text-xs font-mono text-[#52525b] uppercase tracking-widest"
          >powered by docyard</span
        >
      </div>
    </div>
  </div>
</template>
