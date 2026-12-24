"use client";

import { useState } from "react";
import {
  getNextQuestion,
  QuestionDto as QuestionDTO,
  submitAnswer,
  type SubmitResult,
} from "@/client"; // Sesuaikan path output hey-api kamu
import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import {
  CheckCircle2,
  XCircle,
  Flame,
  Trophy,
  ArrowRight,
  Loader2,
} from "lucide-react";
import { MathText } from "./math-text";

interface PracticeArenaProps {
  studentId: string;
  initialQuestion: QuestionDTO;
}

export function PracticeArena({
  studentId,
  initialQuestion,
}: PracticeArenaProps) {
  const [question, setQuestion] = useState<QuestionDTO>(initialQuestion);
  const [selected, setSelected] = useState<string | null>(null);
  const [result, setResult] = useState<SubmitResult | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isLoadingNext, setIsLoadingNext] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const handleSubmit = async () => {
    if (!selected) return;

    setIsSubmitting(true);
    setErrorMsg(null);

    try {
      const { data, error } = await submitAnswer({
        body: {
          student_id: studentId,
          template_id: question.template_id,
          seed: question.seed,
          selected,
        },
      });

      if (error || !data) {
        setErrorMsg(
          (error as { error?: string })?.error || "Gagal mengirim jawaban.",
        );
        return;
      }

      setResult(data);
    } catch {
      setErrorMsg("Terjadi kesalahan jaringan saat mengirim jawaban.");
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleNextQuestion = async () => {
    setIsLoadingNext(true);
    setErrorMsg(null);

    try {
      const { data, error } = await getNextQuestion({
        query: { student_id: studentId },
      });

      if (error || !data) {
        setErrorMsg("Gagal mengambil soal berikutnya.");
        return;
      }

      // Reset state untuk soal baru
      setQuestion(data);
      setSelected(null);
      setResult(null);
    } catch {
      setErrorMsg("Terjadi kesalahan jaringan saat memuat soal.");
    } finally {
      setIsLoadingNext(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* Header Status Mastery (Muncul setelah minimal 1x submit) */}
      {result && (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-card px-4 py-3 text-sm">
          <div className="flex items-center gap-2">
            <Flame className="h-4 w-4 text-orange-500" />
            <span>
              Streak: <strong>{result.mastery.Streak}</strong>
            </span>
            <span className="text-muted-foreground">
              ({result.mastery.TotalAttempts} percobaan)
            </span>
          </div>

          {result.mastery.Mastered ? (
            <Badge className="bg-emerald-600 hover:bg-emerald-600">
              <Trophy className="mr-1 h-3.5 w-3.5" />
              Mastered!
            </Badge>
          ) : (
            <Badge variant="secondary">Sedang Berlatih</Badge>
          )}
        </div>
      )}

      {/* Card Utama Soal */}
      <Card>
        <CardHeader className="space-y-2">
          <div className="flex items-center justify-between">
            <Badge variant="outline">{question.kc_id}</Badge>
            <span className="text-xs text-muted-foreground">
              ID: {question.template_id} #{question.seed}
            </span>
          </div>
          <CardTitle className="text-xl leading-relaxed font-normal">
            <MathText text={question.prompt} />
          </CardTitle>
        </CardHeader>

        <CardContent className="space-y-4">
          {/* Pilihan Jawaban */}
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            {question.options.map((option, index) => {
              const isSelected = selected === option;
              const isCorrectOption = result?.correct_answer === option;
              const isWrongSelected =
                result && isSelected && !result.is_correct;

              let buttonVariant: "default" | "outline" | "destructive" =
                "outline";
              let customClass =
                "justify-start h-auto py-3.5 px-4 text-left font-normal";

              if (!result) {
                if (isSelected) {
                  buttonVariant = "default";
                }
              } else {
                // Styling setelah jawaban disubmit
                if (isCorrectOption) {
                  customClass +=
                    " border-emerald-600 bg-emerald-50 text-emerald-950 hover:bg-emerald-50 dark:bg-emerald-950/40 dark:text-emerald-200";
                } else if (isWrongSelected) {
                  buttonVariant = "destructive";
                } else {
                  customClass += " opacity-60";
                }
              }

              return (
                <Button
                  key={`${option}-${index}`}
                  type="button"
                  variant={buttonVariant}
                  disabled={!!result || isSubmitting}
                  onClick={() => setSelected(option)}
                  className={customClass}
                >
                  <span className="mr-3 flex h-6 w-6 shrink-0 items-center justify-center rounded-full border text-xs font-semibold">
                    {String.fromCharCode(65 + index)}
                  </span>
                  {/* <span className="wrap-break-word">{option}</span> */}
                  <span className="text-base">
                    <MathText text={option} pure />
                  </span>
                </Button>
              );
            })}
          </div>

          {/* Pesan Error API */}
          {errorMsg && (
            <Alert variant="destructive">
              <AlertTitle>Error</AlertTitle>
              <AlertDescription>{errorMsg}</AlertDescription>
            </Alert>
          )}

          {/* Feedback & Pembahasan Langkah Demi Langkah */}
          {result && (
            <Alert
              className={
                result.is_correct
                  ? "border-emerald-600/50 bg-emerald-50/50 dark:bg-emerald-950/20"
                  : "border-destructive/50 bg-destructive/10"
              }
            >
              {result.is_correct ? (
                <CheckCircle2 className="h-4 w-4 text-emerald-600" />
              ) : (
                <XCircle className="h-4 w-4 text-destructive" />
              )}
              <AlertTitle className="font-semibold">
                {result.is_correct ? (
                  "Jawaban Benar!"
                ) : (
                  <>
                    Kurang Tepat — Jawaban benar:{" "}
                    <MathText text={result.correct_answer} pure />
                  </>
                )}
              </AlertTitle>
              <AlertDescription className="mt-2 whitespace-pre-line text-sm leading-relaxed text-foreground/90">
                <MathText text={result.steps} />
              </AlertDescription>
            </Alert>
          )}
        </CardContent>

        <CardFooter className="flex justify-end border-t pt-4">
          {!result ? (
            <Button
              onClick={handleSubmit}
              disabled={!selected || isSubmitting}
              className="w-full sm:w-auto"
            >
              {isSubmitting && (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              )}
              Cek Jawaban
            </Button>
          ) : (
            <Button
              onClick={handleNextQuestion}
              disabled={isLoadingNext}
              className="w-full sm:w-auto"
            >
              {isLoadingNext ? (
                <Loader2 className="mr-2 h-4 w-4 animate-spin" />
              ) : (
                <ArrowRight className="mr-2 h-4 w-4" />
              )}
              Soal Berikutnya
            </Button>
          )}
        </CardFooter>
      </Card>
    </div>
  );
}
