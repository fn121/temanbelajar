import { Suspense } from "react";
import { getNextQuestion } from "@/client"; // Sesuaikan path output hey-api kamu
import { PracticeArena } from "./practice-arena";
import { PracticeSkeleton } from "./practice-skeleton";

async function PracticeLoader({ studentId }: { studentId: string }) {
  const { data: initialQuestion, error } = await getNextQuestion({
    query: { student_id: studentId },
  });

  if (error || !initialQuestion) {
    return (
      <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-6 text-center text-destructive">
        Gagal memuat soal latihan. Pastikan server backend berjalan.
      </div>
    );
  }

  return (
    <PracticeArena studentId={studentId} initialQuestion={initialQuestion} />
  );
}

export default function PracticePage() {
  const studentId = "student-123";

  return (
    <main className="container mx-auto max-w-2xl px-4 py-10">
      <Suspense fallback={<PracticeSkeleton />}>
        <PracticeLoader studentId={studentId} />
      </Suspense>
    </main>
  );
}
