<script setup lang="ts">
import { ref, onMounted } from "vue";
import AppHeader from "./components/AppHeader.vue";
import AppSidebar from "./components/AppSidebar.vue";
import ChatArea from "./components/ChatArea.vue";
import {
  getStats,
  getDocuments,
  type DocumentInfo,
  type StatsResponse,
} from "./api";

const stats = ref<StatsResponse>({ document_count: 0, chunk_count: 0 });
const documents = ref<DocumentInfo[]>([]);

const loadData = async () => {
  try {
    const [statsData, docsData] = await Promise.all([
      getStats(),
      getDocuments(),
    ]);
    stats.value = statsData;
    documents.value = docsData;
  } catch (error) {
    console.error("加载数据失败:", error);
  }
};

const handleUploadSuccess = () => {
  loadData();
};

onMounted(() => {
  loadData();
});
</script>

<template>
  <div class="app">
    <AppHeader :stats="stats" />
    <main class="main">
      <AppSidebar
        :documents="documents"
        @upload-success="handleUploadSuccess"
      />
      <ChatArea :has-documents="documents.length > 0" />
    </main>
  </div>
</template>

<style scoped>
.app {
  display: flex;
  flex-direction: column;
  height: 100vh;
}

.main {
  display: flex;
  flex: 1;
  overflow: hidden;
}
</style>
