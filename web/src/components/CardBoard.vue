<script setup lang="ts">
import type { Card } from '../types'
defineProps<{ cards: Card[] }>()
</script>

<template>
  <el-row :gutter="16">
    <el-col v-for="card in cards" :key="card.id" :span="8">
      <el-card class="idea-card">
        <template #header><strong>{{ card.title }}</strong></template>
        <p>{{ card.body }}</p>
        <el-tag>{{ card.visibility }}</el-tag>
        <el-tag type="success">{{ card.status }}</el-tag>
      </el-card>
    </el-col>
  </el-row>
</template>

<style scoped>.idea-card { margin-bottom: 16px; min-height: 180px }</style>
