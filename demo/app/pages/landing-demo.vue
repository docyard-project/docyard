<script setup lang="ts">
definePageMeta({ layout: "docs" });
</script>

<template>
  <div class="landing-demo dy-column dy-column--wide">
    <DocsPageHeader
      title="Landing page blocks"
      description="The building blocks for a project landing page, shown inside the docs layout."
    />

    <LandingSection
      index="01"
      title="What you get"
      subtitle="A quick tour of the landing-page building blocks (LandingSection, LandingChooser, LandingFamilyLabel, LandingUseCase, LandingCta)."
    >
      <LandingChooser
        :rows="[
          {
            have: 'Markdown docs',
            use: 'DocyardCallout, DocyardFigure, DocyardTable',
            why: 'Author content once, render consistently.',
          },
          {
            have: 'A Python/TS/Rust codebase',
            use: 'docyard extract',
            why: 'Generate API reference pages from the source.',
          },
        ]"
      />
    </LandingSection>

    <LandingFamilyLabel label="Use cases" />

    <LandingSection index="02" title="Where it fits" align="wide">
      <LandingUseCase
        index="1"
        domain="docs"
        title="Documenting a Python library"
        systems="griffe"
        :related="[
          { label: 'API extraction demo', to: '/api/docyard_demo_py' },
        ]"
      >
        <template #prose>
          <p>
            Point docyard at a Python package and get a browsable API reference
            next to your prose docs, without a separate doc-generation step.
          </p>
        </template>
        <template #code>
          <pre><code>docyard build</code></pre>
        </template>
      </LandingUseCase>
    </LandingSection>

    <LandingCta
      command="bun add @docyard/theme"
      :links="[
        { label: 'Back to the tour', href: '/' },
        {
          label: 'GitHub',
          href: 'https://github.com/docyard-project/docyard',
          external: true,
        },
      ]"
      :specs="[
        { key: 'Runtime', value: 'Nuxt 4' },
        { key: 'License', value: 'Apache-2.0' },
      ]"
    />
  </div>
</template>

<style scoped>
.landing-demo {
  display: flex;
  flex-direction: column;
  gap: 2rem;
  padding-bottom: 1.5rem;
}
/* The flex gap already separates the header from the first section; trim
 * the header's margin so the total matches every other page type. */
.landing-demo > :deep(.dy-page-header) {
  margin-bottom: calc(var(--dy-header-gap) - 2rem);
}
/* Sections align with the shared column edge. */
.landing-demo :deep(.ls) {
  padding-inline: 0;
}
</style>
