<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import CardBoard from '../components/CardBoard.vue'
import { useCardsStore } from '../stores/cards'
const route = useRoute()
const cards = useCardsStore()
onMounted(() => cards.search(String(route.params.id)))
</script>

<template><main><header><h1>灵感协作空间</h1><el-input v-model="cards.query" placeholder="搜索标题、正文或标签" @keyup.enter="cards.search(String(route.params.id))"/></header><CardBoard :cards="cards.items"/></main></template>
<style scoped>main { padding: 24px } header { display:flex; gap:24px; align-items:center; margin-bottom:24px } header .el-input { max-width: 520px }</style>
