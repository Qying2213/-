<script setup lang="ts">
import { ref, nextTick, computed } from "vue";
import { queryKnowledge, type ChatMessage } from "../api";

const props = defineProps<{
  hasDocuments: boolean;
}>();

const messages = ref<ChatMessage[]>([]);
const inputText = ref("");
const isLoading = ref(false);
const chatMessagesEl = ref<HTMLElement | null>(null);

const canSend = computed(() => {
  return inputText.value.trim() && !isLoading.value && props.hasDocuments;
});

const sendMessage = async () => {
  if (!canSend.value) return;

  const question = inputText.value.trim();
  inputText.value = "";

  // Add user message
  messages.value.push({
    id: crypto.randomUUID(),
    type: "user",
    content: question,
    timestamp: new Date(),
  });

  await nextTick();
  scrollToBottom();

  // Start loading
  isLoading.value = true;

  try {
    const response = await queryKnowledge(question);
    messages.value.push({
      id: crypto.randomUUID(),
      type: "assistant",
      content: response.answer,
      timestamp: new Date(),
    });
  } catch (error: any) {
    messages.value.push({
      id: crypto.randomUUID(),
      type: "assistant",
      content: "抱歉，查询出现错误：" + (error.message || "未知错误"),
      timestamp: new Date(),
    });
  } finally {
    isLoading.value = false;
    await nextTick();
    scrollToBottom();
  }
};

const scrollToBottom = () => {
  if (chatMessagesEl.value) {
    chatMessagesEl.value.scrollTop = chatMessagesEl.value.scrollHeight;
  }
};

const handleKeydown = (e: KeyboardEvent) => {
  if (e.key === "Enter" && !e.shiftKey) {
    e.preventDefault();
    sendMessage();
  }
};

const formatContent = (content: string) => {
  return content
    .replace(/\n/g, "<br>")
    .replace(/`([^`]+)`/g, "<code>$1</code>");
};
</script>

<template>
  <section class="chat-area">
    <div ref="chatMessagesEl" class="chat-messages">
      <!-- Welcome message -->
      <div v-if="messages.length === 0" class="welcome-message">
        <div class="welcome-icon">
          <svg
            width="64"
            height="64"
            viewBox="0 0 24 24"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <circle
              cx="12"
              cy="12"
              r="10"
              stroke="currentColor"
              stroke-width="2"
            />
            <path
              d="M9 9H9.01M15 9H15.01"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
            />
            <path
              d="M8 13C8.5 14.5 10 16 12 16C14 16 15.5 14.5 16 13"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
            />
          </svg>
        </div>
        <h2>欢迎使用智能知识库助手</h2>
        <p>上传文档后，您可以向我提问任何与文档相关的问题</p>
        <div class="features">
          <div class="feature">
            <span class="feature-icon">📄</span>
            <span>支持 PDF/Markdown</span>
          </div>
          <div class="feature">
            <span class="feature-icon">🔍</span>
            <span>智能语义搜索</span>
          </div>
          <div class="feature">
            <span class="feature-icon">🤖</span>
            <span>AI 驱动回答</span>
          </div>
        </div>
      </div>

      <!-- Messages -->
      <div
        v-for="message in messages"
        :key="message.id"
        class="message"
        :class="message.type"
      >
        <div class="message-avatar">
          {{ message.type === "user" ? "👤" : "🤖" }}
        </div>
        <div
          class="message-content"
          v-html="formatContent(message.content)"
        ></div>
      </div>

      <!-- Loading indicator -->
      <div v-if="isLoading" class="message assistant loading">
        <div class="message-avatar">🤖</div>
        <div class="message-content">
          <div class="dot"></div>
          <div class="dot"></div>
          <div class="dot"></div>
        </div>
      </div>
    </div>

    <div class="chat-input-wrapper">
      <div class="chat-input-container">
        <textarea
          v-model="inputText"
          :placeholder="hasDocuments ? '输入您的问题...' : '请先上传文档...'"
          :disabled="!hasDocuments"
          rows="1"
          @keydown="handleKeydown"
        ></textarea>
        <button class="send-btn" :disabled="!canSend" @click="sendMessage">
          <svg
            width="20"
            height="20"
            viewBox="0 0 24 24"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <line
              x1="22"
              y1="2"
              x2="11"
              y2="13"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
            <polygon
              points="22,2 15,22 11,13 2,9"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </button>
      </div>
      <p class="input-hint">按 Enter 发送，Shift + Enter 换行</p>
    </div>
  </section>
</template>

<style scoped>
.chat-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: var(--bg-primary);
}

.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* Welcome Message */
.welcome-message {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  text-align: center;
  animation: fadeIn 0.5s ease;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.welcome-icon {
  color: var(--accent-primary);
  margin-bottom: 24px;
  animation: float 3s ease-in-out infinite;
}

@keyframes float {
  0%,
  100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-10px);
  }
}

.welcome-message h2 {
  font-size: 1.75rem;
  margin-bottom: 8px;
  background: var(--accent-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.welcome-message p {
  color: var(--text-secondary);
  margin-bottom: 32px;
}

.features {
  display: flex;
  gap: 24px;
}

.feature {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 20px;
  background: var(--bg-secondary);
  border-radius: var(--radius-md);
  border: 1px solid var(--border-color);
}

.feature-icon {
  font-size: 1.25rem;
}

/* Chat Messages */
.message {
  display: flex;
  gap: 12px;
  max-width: 80%;
  animation: messageIn 0.3s ease;
}

@keyframes messageIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.message.user {
  align-self: flex-end;
  flex-direction: row-reverse;
}

.message-avatar {
  width: 36px;
  height: 36px;
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  font-size: 1.25rem;
}

.message.user .message-avatar {
  background: var(--accent-gradient);
}

.message.assistant .message-avatar {
  background: var(--bg-tertiary);
}

.message-content {
  padding: 12px 16px;
  border-radius: var(--radius-lg);
  line-height: 1.6;
}

.message-content :deep(code) {
  background: rgba(0, 0, 0, 0.3);
  padding: 2px 6px;
  border-radius: 4px;
  font-family: monospace;
}

.message.user .message-content {
  background: var(--accent-gradient);
  color: white;
  border-bottom-right-radius: 4px;
}

.message.assistant .message-content {
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-bottom-left-radius: 4px;
}

/* Loading indicator */
.message.loading .message-content {
  display: flex;
  gap: 4px;
  padding: 16px 20px;
}

.dot {
  width: 8px;
  height: 8px;
  background: var(--accent-primary);
  border-radius: 50%;
  animation: bounce 1.4s infinite ease-in-out both;
}

.dot:nth-child(1) {
  animation-delay: -0.32s;
}
.dot:nth-child(2) {
  animation-delay: -0.16s;
}

@keyframes bounce {
  0%,
  80%,
  100% {
    transform: scale(0);
  }
  40% {
    transform: scale(1);
  }
}

/* Chat Input */
.chat-input-wrapper {
  padding: 20px 24px;
  border-top: 1px solid var(--border-color);
  background: var(--bg-secondary);
}

.chat-input-container {
  display: flex;
  gap: 12px;
  align-items: flex-end;
  background: var(--bg-tertiary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-lg);
  padding: 12px 16px;
  transition: border-color var(--transition-fast);
}

.chat-input-container:focus-within {
  border-color: var(--accent-primary);
  box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.1);
}

.chat-input-container textarea {
  flex: 1;
  background: transparent;
  border: none;
  color: var(--text-primary);
  font-family: var(--font-family);
  font-size: 0.95rem;
  resize: none;
  max-height: 120px;
  line-height: 1.5;
}

.chat-input-container textarea::placeholder {
  color: var(--text-muted);
}

.chat-input-container textarea:focus {
  outline: none;
}

.chat-input-container textarea:disabled {
  cursor: not-allowed;
}

.send-btn {
  width: 40px;
  height: 40px;
  border-radius: var(--radius-md);
  border: none;
  background: var(--accent-gradient);
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all var(--transition-fast);
  flex-shrink: 0;
}

.send-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.send-btn:not(:disabled):hover {
  transform: scale(1.05);
  box-shadow: var(--shadow-glow);
}

.input-hint {
  font-size: 0.75rem;
  color: var(--text-muted);
  text-align: center;
  margin-top: 8px;
}
</style>
