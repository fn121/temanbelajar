"use server";

import {
  getNextQuestion,
  submitAnswer,
  type QuestionDto,
  type SubmitResult,
} from "@/client";
export async function submitAnswerAction(payload: {
  studentId: string;
  templateId: string;
  seed: number;
  selected: string;
}): Promise<{ data?: SubmitResult; error?: string }> {
  try {
    const { data, error } = await submitAnswer({
      body: {
        student_id: payload.studentId,
        template_id: payload.templateId,
        seed: payload.seed,
        selected: payload.selected,
      },
    });

    if (error || !data) {
      return {
        error:
          (error as { error?: string })?.error || "Gagal mengirim jawaban.",
      };
    }

    return { data };
  } catch {
    return { error: "Terjadi kesalahan jaringan saat mengirim jawaban." };
  }
}

export async function getNextQuestionAction(
  studentId: string,
): Promise<{ data?: QuestionDto; error?: string }> {
  try {
    const { data, error, response } = await getNextQuestion({
      query: { student_id: studentId },
    });

    console.log({ req_url: response?.url });

    if (error || !data) {
      return { error: "Gagal mengambil soal berikutnya." };
    }

    return { data };
  } catch {
    return { error: "Terjadi kesalahan jaringan saat memuat soal." };
  }
}
