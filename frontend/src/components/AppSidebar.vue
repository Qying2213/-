<script setup lang="ts">
import { ref } from "vue";
import { uploadDocument, type DocumentInfo } from "../api";

defineProps<{
  documents: DocumentInfo[];
}>();

const emit = defineEmits<{
  (e: "upload-success"): void;
}>();

const isDragging = ref(false);
const isUploading = ref(false);
const uploadProgress = ref(0);
const uploadText = ref("");

const handleDragOver = (e: DragEvent) => {
  e.preventDefault();
  isDragging.value = true;
};

const handleDragLeave = () => {
  isDragging.value = false;
};

const handleDrop = async (e: DragEvent) => {
  e.preventDefault();
  isDragging.value = false;
  const files = e.dataTransfer?.files;
  if (files && files.length > 0 && files[0]) {
    await handleUpload(files[0]);
  }
};

const handleFileSelect = async (e: Event) => {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  if (file) {
    await handleUpload(file);
    input.value = "";
  }
};

const handleUpload = async (file: File) => {
  const validExtensions = [".pdf", ".md", ".markdown"];
  const ext = "." + file.name.split(".").pop()?.toLowerCase();

  if (!validExtensions.includes(ext)) {
    alert("只支持 PDF 和 Markdown 文件");
    return;
  }

  isUploading.value = true;
  uploadProgress.value = 0;
  uploadText.value = "正在上传...";

  // Simulate progress
  const interval = setInterval(() => {
    if (uploadProgress.value < 90) {
      uploadProgress.value += 10;
    }
  }, 100);

  try {
    await uploadDocument(file);
    clearInterval(interval);
    uploadProgress.value = 100;
    uploadText.value = "上传成功！";
    emit("upload-success");

    setTimeout(() => {
      isUploading.value = false;
    }, 1500);
  } catch (error: any) {
    clearInterval(interval);
    uploadText.value = error.message || "上传失败";
    setTimeout(() => {
      isUploading.value = false;
    }, 2000);
  }
};

const getDocTypeIcon = (type: string) => {
  return type === "pdf" ? "PDF" : "MD";
};
</script>

<template>
  <aside class="sidebar">
    <div class="upload-section">
      <h3>上传文档</h3>
      <div
        class="upload-zone"
        :class="{ dragover: isDragging }"
        @click="($refs.fileInput as HTMLInputElement).click()"
        @dragover="handleDragOver"
        @dragleave="handleDragLeave"
        @drop="handleDrop"
      >
        <div class="upload-icon">
          <svg
            width="48"
            height="48"
            viewBox="0 0 24 24"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <path
              d="M21 15V19C21 19.5304 20.7893 20.0391 20.4142 20.4142C20.0391 20.7893 19.5304 21 19 21H5C4.46957 21 3.96086 20.7893 3.58579 20.4142C3.21071 20.0391 3 19.5304 3 19V15"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
            <polyline
              points="17,8 12,3 7,8"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
            <line
              x1="12"
              y1="3"
              x2="12"
              y2="15"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </div>
        <p class="upload-text">拖拽文件到这里</p>
        <p class="upload-hint">或点击选择文件</p>
        <p class="upload-formats">支持 PDF、Markdown</p>
        <input
          ref="fileInput"
          type="file"
          accept=".pdf,.md,.markdown"
          hidden
          @change="handleFileSelect"
        />
      </div>
      <div v-if="isUploading" class="upload-progress">
        <div class="progress-bar">
          <div
            class="progress-fill"
            :style="{ width: uploadProgress + '%' }"
          ></div>
        </div>
        <p class="progress-text">{{ uploadText }}</p>
      </div>
    </div>

    <div class="documents-section">
      <h3>已上传文档</h3>
      <div class="documents-list">
        <p v-if="documents.length === 0" class="empty-text">暂无文档</p>
        <div v-for="doc in documents" :key="doc.id" class="document-item">
          <div class="document-icon">{{ getDocTypeIcon(doc.type) }}</div>
          <div class="document-info">
            <div class="document-name" :title="doc.filename">
              {{ doc.filename }}
            </div>
            <div class="document-meta">{{ doc.chunk_count }} 个知识块</div>
          </div>
        </div>
      </div>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  width: 320px;
  background: var(--bg-secondary);
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.sidebar h3 {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-secondary);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 16px;
}

.upload-section {
  padding: 20px;
  border-bottom: 1px solid var(--border-color);
}

.upload-zone {
  border: 2px dashed var(--border-color);
  border-radius: var(--radius-lg);
  padding: 32px 20px;
  text-align: center;
  cursor: pointer;
  transition: all var(--transition-normal);
  background: var(--bg-tertiary);
}

.upload-zone:hover,
.upload-zone.dragover {
  border-color: var(--accent-primary);
  background: rgba(99, 102, 241, 0.05);
  transform: scale(1.02);
}

.upload-zone.dragover {
  box-shadow: var(--shadow-glow);
}

.upload-icon {
  color: var(--text-muted);
  margin-bottom: 12px;
  transition: color var(--transition-normal);
}

.upload-zone:hover .upload-icon {
  color: var(--accent-primary);
}

.upload-text {
  font-size: 0.95rem;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.upload-hint {
  font-size: 0.8rem;
  color: var(--text-muted);
  margin-bottom: 8px;
}

.upload-formats {
  font-size: 0.75rem;
  color: var(--accent-primary);
  font-weight: 500;
}

.upload-progress {
  margin-top: 16px;
}

.progress-bar {
  height: 6px;
  background: var(--bg-tertiary);
  border-radius: 3px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: var(--accent-gradient);
  border-radius: 3px;
  transition: width var(--transition-normal);
}

.progress-text {
  font-size: 0.8rem;
  color: var(--text-secondary);
  text-align: center;
  margin-top: 8px;
}

.documents-section {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
}

.documents-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.empty-text {
  color: var(--text-muted);
  font-size: 0.875rem;
  text-align: center;
  padding: 20px;
}

.document-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: var(--bg-tertiary);
  border-radius: var(--radius-md);
  transition: all var(--transition-fast);
  animation: slideIn 0.3s ease;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateX(-10px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

.document-item:hover {
  background: var(--bg-hover);
  transform: translateX(4px);
}

.document-icon {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--accent-gradient);
  border-radius: var(--radius-sm);
  color: white;
  font-size: 0.75rem;
  font-weight: 600;
}

.document-info {
  flex: 1;
  min-width: 0;
}

.document-name {
  font-size: 0.875rem;
  font-weight: 500;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.document-meta {
  font-size: 0.75rem;
  color: var(--text-muted);
}
</style>
