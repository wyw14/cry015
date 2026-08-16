<script setup lang="ts">
import type { Parcel } from '../types'
defineProps<{ parcels: Parcel[] }>()
</script>

<template>
  <el-row :gutter="16">
    <el-col v-for="parcel in parcels" :key="parcel.id" :span="8">
      <el-parcel class="idea-parcel">
        <template #header><strong>{{ parcel.title }}</strong></template>
        <p>{{ parcel.body }}</p>
        <el-tag>{{ parcel.visibility }}</el-tag>
        <el-tag type="success">{{ parcel.status }}</el-tag>
      </el-parcel>
    </el-col>
  </el-row>
</template>

<style scoped>.idea-parcel { margin-bottom: 16px; min-height: 180px }</style>
