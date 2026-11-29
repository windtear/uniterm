<template>
  <div v-if="visible" class="ssh-only-optional-stub" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { SSH_ONLY } from '../features/sshOnly'

const props = defineProps<{ visible?: boolean }>()
const visible = computed(() => props.visible ?? !SSH_ONLY)
</script>

<style scoped>
.ssh-only-optional-stub {
  display: none;
}
</style>
