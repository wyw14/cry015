<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import ParcelBoard from '../components/ParcelBoard.vue'
import { useParcelsStore } from '../stores/parcels'
const route = useRoute()
const parcels = useParcelsStore()
onMounted(() => parcels.search(String(route.params.id)))
</script>

<template><main><header><h1>灵感协作站点</h1><el-input v-model="parcels.query" placeholder="搜索标题、正文或标签" @keyup.enter="parcels.search(String(route.params.id))"/></header><ParcelBoard :parcels="parcels.items"/></main></template>
<style scoped>main { padding: 24px } header { display:flex; gap:24px; align-items:center; margin-bottom:24px } header .el-input { max-width: 520px }</style>
