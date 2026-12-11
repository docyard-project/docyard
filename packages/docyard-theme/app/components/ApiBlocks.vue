<script setup lang="ts">
import type { ApiView, DocyardItem } from "../types/docyard-api";
import { unlinkedSee } from "../utils/apiRefs";
import { nestedModules, type PageBlock } from "../utils/apiSections";

// The headed parts of a page body, in the order `pageBlocks` gives them. The
// subject is the item of the page, or the API's root on the index.
defineProps<{
  subject: DocyardItem | null;
  blocks: PageBlock[];
  view: ApiView;
}>();
</script>

<template>
  <template v-for="block in blocks" :key="block.id">
    <ApiMembers
      v-if="block.type === 'members' && block.group"
      :id="block.id"
      :group="block.group"
    />

    <section v-else :aria-labelledby="block.id" class="api-block">
      <ApiHeading :id="block.id">{{ block.label }}</ApiHeading>

      <template v-if="subject">
        <template v-if="block.type === 'overloads'">
          <div
            v-for="(o, i) in subject.overloads"
            :key="i"
            class="api-overload"
          >
            <ApiSignature
              :signature="o.signature"
              :refs="subject.refs"
              :label="`Overload ${i + 1}`"
            />
            <ApiMarkdown v-if="o.doc" :text="o.doc" />
            <ApiParams
              v-if="o.params?.length"
              :params="o.params"
              :refs="subject.refs"
              :label="`Parameters of overload ${i + 1}`"
            />
            <ApiTypedRows
              v-if="o.returns?.type || o.returns?.doc"
              :rows="[o.returns]"
              :refs="subject.refs"
              :label="`Returns of overload ${i + 1}`"
            />
          </div>
        </template>

        <ApiTypeParams
          v-else-if="block.type === 'typeParams' && subject.typeParams"
          :params="subject.typeParams"
          :refs="subject.refs"
          :label="block.label"
        />

        <ApiParams
          v-else-if="block.type === 'params' && subject.params"
          :params="subject.params"
          :refs="subject.refs"
          :label="block.label"
        />

        <ApiTypedRows
          v-else-if="block.type === 'returns' && subject.returns"
          :rows="[subject.returns]"
          :refs="subject.refs"
          :label="block.label"
        />

        <ApiTypedRows
          v-else-if="block.type === 'yields' && subject.yields"
          :rows="[subject.yields]"
          :refs="subject.refs"
          :label="block.label"
        />

        <ApiTypedRows
          v-else-if="block.type === 'raises' && subject.raises"
          :rows="subject.raises"
          :refs="subject.refs"
          :label="block.label"
        />

        <ApiHttp
          v-else-if="
            (block.type === 'request' ||
              block.type === 'responses' ||
              block.type === 'security') &&
            subject.http
          "
          :http="subject.http"
          :part="block.type"
          :schemes="view.file.securitySchemes"
          :refs="subject.refs"
        />

        <ApiExamples
          v-else-if="block.type === 'examples' && subject.examples"
          :examples="subject.examples"
        />

        <template v-else-if="block.type === 'section' && block.section">
          <ApiMarkdown :text="block.section.markdown" />
          <ApiSee
            v-if="
              block.withSee &&
              subject.see &&
              unlinkedSee(subject.see, block.section.markdown).length > 0
            "
            :links="unlinkedSee(subject.see, block.section.markdown)"
          />
        </template>

        <ApiSee
          v-else-if="block.type === 'see' && subject.see"
          :links="subject.see"
        />
      </template>

      <ApiLinkList
        v-if="block.type === 'derived'"
        :items="view.derived"
        :label="block.label"
      />
      <ApiLinkList
        v-else-if="block.type === 'aliases'"
        :items="view.aliases"
        :label="block.label"
        qualified
      />
      <ApiLinkList
        v-else-if="block.type === 'modules'"
        :items="nestedModules(view.index)"
        :label="block.label"
        qualified
      />
    </section>
  </template>
</template>

<style scoped>
.api-block {
  min-width: 0;
}
.api-overload {
  margin-bottom: 1.5rem;
}
</style>
