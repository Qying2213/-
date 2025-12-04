// API types
export interface DocumentInfo {
  id: string;
  filename: string;
  type: string;
  size: number;
  uploaded_at: string;
  chunk_count: number;
}

export interface QueryResponse {
  question: string;
  answer: string;
  num_sources: number;
}

export interface StatsResponse {
  document_count: number;
  chunk_count: number;
}

export interface ChatMessage {
  id: string;
  type: "user" | "assistant";
  content: string;
  timestamp: Date;
}

// API base URL
const API_BASE = import.meta.env.DEV ? "http://localhost:8080" : "";

// Upload document
export async function uploadDocument(file: File): Promise<DocumentInfo> {
  const formData = new FormData();
  formData.append("file", file);

  const response = await fetch(`${API_BASE}/api/upload`, {
    method: "POST",
    body: formData,
  });

  const data = await response.json();
  if (!response.ok) {
    throw new Error(data.error || "上传失败");
  }

  return data.document;
}

// Query knowledge base
export async function queryKnowledge(question: string): Promise<QueryResponse> {
  const response = await fetch(`${API_BASE}/api/query`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({ question }),
  });

  const data = await response.json();
  if (!response.ok) {
    throw new Error(data.error || "查询失败");
  }

  return data;
}

// Get documents list
export async function getDocuments(): Promise<DocumentInfo[]> {
  const response = await fetch(`${API_BASE}/api/documents`);
  const data = await response.json();
  return data.documents || [];
}

// Get stats
export async function getStats(): Promise<StatsResponse> {
  const response = await fetch(`${API_BASE}/api/stats`);
  return await response.json();
}
