<script lang="ts">
    import { createEventDispatcher, onDestroy, onMount } from "svelte";

    export let isRecording = false;
    export let disabled = false;
    export let lang = "en-US";

    interface SpeechRecognitionAlternativeLike {
        transcript: string;
        confidence: number;
    }

    interface SpeechRecognitionResultLike {
        readonly isFinal: boolean;
        readonly length: number;
        [index: number]: SpeechRecognitionAlternativeLike;
    }

    interface SpeechRecognitionResultListLike {
        readonly length: number;
        [index: number]: SpeechRecognitionResultLike;
    }

    interface SpeechRecognitionEventLike extends Event {
        readonly resultIndex: number;
        readonly results: SpeechRecognitionResultListLike;
    }

    interface SpeechRecognitionErrorEventLike extends Event {
        readonly error: string;
        readonly message?: string;
    }

    interface SpeechRecognitionLike extends EventTarget {
        lang: string;
        continuous: boolean;
        interimResults: boolean;
        maxAlternatives: number;
        onstart: ((this: SpeechRecognitionLike, ev: Event) => void) | null;
        onresult: ((this: SpeechRecognitionLike, ev: SpeechRecognitionEventLike) => void) | null;
        onerror: ((this: SpeechRecognitionLike, ev: SpeechRecognitionErrorEventLike) => void) | null;
        onend: ((this: SpeechRecognitionLike, ev: Event) => void) | null;
        start(): void;
        stop(): void;
        abort(): void;
    }

    type SpeechRecognitionConstructor = new () => SpeechRecognitionLike;

    const dispatch = createEventDispatcher<{
        audioRecorded: { text: string; error?: string };
        transcript: { text: string };
    }>();

    let recognition: SpeechRecognitionLike | null = null;
    let isSupported = false;
    let recordingTime = 0;
    let recordingInterval: number | null = null;
    let finalTranscript = "";
    let interimTranscript = "";
    let lastErrorMessage: string | null = null;
    let manualStop = false;

    function getSpeechRecognitionCtor(): SpeechRecognitionConstructor | null {
        if (typeof window === "undefined") return null;
        const win = window as unknown as {
            SpeechRecognition?: SpeechRecognitionConstructor;
            webkitSpeechRecognition?: SpeechRecognitionConstructor;
        };
        return win.SpeechRecognition || win.webkitSpeechRecognition || null;
    }

    onMount(() => {
        isSupported = getSpeechRecognitionCtor() !== null;
    });

    onDestroy(() => {
        cleanupTimer();
        if (recognition) {
            try {
                recognition.onresult = null;
                recognition.onerror = null;
                recognition.onend = null;
                recognition.abort();
            } catch {
                // ignore cleanup errors
            }
            recognition = null;
        }
    });

    function cleanupTimer() {
        if (recordingInterval !== null) {
            clearInterval(recordingInterval);
            recordingInterval = null;
        }
    }

    function mapRecognitionError(code: string): string {
        switch (code) {
            case "not-allowed":
            case "service-not-allowed":
                return "Permissão do microfone negada. Libere o acesso nas configurações do navegador.";
            case "audio-capture":
                return "Nenhum microfone encontrado. Verifique seu dispositivo de áudio.";
            case "no-speech":
                return "Nenhuma fala foi detectada. Tente falar mais perto do microfone.";
            case "network":
                return "Erro de rede no reconhecimento de voz do navegador. Verifique sua conexão.";
            case "language-not-supported":
                return `Idioma (${lang}) não suportado pelo reconhecimento de voz deste navegador.`;
            default:
                return "Não foi possível transcrever o áudio. Tente novamente ou digite abaixo.";
        }
    }

    function startRecording() {
        const SpeechRecognitionCtor = getSpeechRecognitionCtor();
        if (!SpeechRecognitionCtor) {
            dispatch("audioRecorded", {
                text: "",
                error: "Reconhecimento de voz não suportado neste navegador. Use Chrome, Edge ou Safari.",
            });
            return;
        }

        // Stop TTS playback so the microphone doesn't capture AI audio
        if (typeof window !== "undefined" && "speechSynthesis" in window) {
            window.speechSynthesis.cancel();
        }

        finalTranscript = "";
        interimTranscript = "";
        lastErrorMessage = null;
        manualStop = false;
        recordingTime = 0;

        try {
            const instance = new SpeechRecognitionCtor();
            instance.lang = lang || "en-US";
            instance.continuous = true;
            instance.interimResults = true;
            instance.maxAlternatives = 1;

            instance.onstart = () => {
                isRecording = true;
                cleanupTimer();
                recordingInterval = window.setInterval(() => {
                    recordingTime++;
                }, 1000);
            };

            instance.onresult = (event: SpeechRecognitionEventLike) => {
                let finalChunk = "";
                let interimChunk = "";

                for (let i = event.resultIndex; i < event.results.length; i++) {
                    const result = event.results[i];
                    const piece = result[0]?.transcript || "";
                    if (result.isFinal) {
                        finalChunk += piece;
                    } else {
                        interimChunk += piece;
                    }
                }

                if (finalChunk) {
                    finalTranscript = `${finalTranscript} ${finalChunk}`.replace(/\s+/g, " ").trim();
                }
                interimTranscript = interimChunk.trim();

                const liveText = `${finalTranscript} ${interimTranscript}`.replace(/\s+/g, " ").trim();
                dispatch("transcript", { text: liveText });
            };

            instance.onerror = (event: SpeechRecognitionErrorEventLike) => {
                if (event.error === "aborted" && manualStop) {
                    return;
                }
                lastErrorMessage = mapRecognitionError(event.error);
            };

            instance.onend = () => {
                cleanupTimer();
                isRecording = false;
                recognition = null;

                const combined = `${finalTranscript} ${interimTranscript}`.replace(/\s+/g, " ").trim();
                if (combined) {
                    dispatch("audioRecorded", { text: combined });
                } else {
                    dispatch("audioRecorded", {
                        text: "",
                        error: lastErrorMessage || "Nenhuma fala foi detectada. Tente novamente.",
                    });
                }
            };

            recognition = instance;
            instance.start();
        } catch (error) {
            cleanupTimer();
            isRecording = false;
            recognition = null;
            console.error("Erro ao iniciar reconhecimento de voz:", error);
            dispatch("audioRecorded", {
                text: "",
                error: "Não foi possível iniciar o reconhecimento de voz.",
            });
        }
    }

    function stopRecording() {
        manualStop = true;
        if (recognition) {
            try {
                recognition.stop();
            } catch {
                cleanupTimer();
                isRecording = false;
                recognition = null;
            }
        }
    }

    function toggleRecording() {
        if (isRecording) {
            stopRecording();
        } else {
            startRecording();
        }
    }

    function formatTime(seconds: number): string {
        const mins = Math.floor(seconds / 60);
        const secs = seconds % 60;
        return `${mins}:${secs.toString().padStart(2, "0")}`;
    }
</script>

<button
    class="audioButton"
    class:recording={isRecording}
    class:unsupported={!isSupported}
    on:click={toggleRecording}
    {disabled}
    type="button"
    title={isRecording
        ? "Parar gravação e enviar"
        : isSupported
          ? `Falar (${lang})`
          : "Reconhecimento de voz indisponível neste navegador"}
    aria-label={isRecording ? "Parar gravação" : "Iniciar gravação por voz"}
>
    {#if isRecording}
        <div class="recordingIndicator">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
                <rect x="6" y="6" width="12" height="12" rx="2" />
            </svg>
            <span class="recordingTime">{formatTime(recordingTime)}</span>
        </div>
    {:else}
        <svg width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
            <path
                d="M12 14c1.66 0 3-1.34 3-3V5c0-1.66-1.34-3-3-3S9 3.34 9 5v6c0 1.66 1.34 3 3 3z"
            />
            <path
                d="M17 11c0 2.76-2.24 5-5 5s-5-2.24-5-5H5c0 3.53 2.61 6.43 6 6.92V21h2v-3.08c3.39-.49 6-3.39 6-6.92h-2z"
            />
        </svg>
    {/if}
</button>

<style>
    .audioButton {
        background: none;
        border: none;
        color: #bbb;
        cursor: pointer;
        padding: 0.5rem;
        border-radius: 0.25rem;
        display: flex;
        align-items: center;
        gap: 0.5rem;
        transition: all 0.3s ease;
    }

    .audioButton:hover:not(:disabled) {
        color: #fff;
        background-color: #333;
    }

    .audioButton:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .audioButton.unsupported {
        opacity: 0.6;
    }

    .audioButton.recording {
        color: #ff4444;
        animation: pulse 1.5s ease-in-out infinite;
    }

    @keyframes pulse {
        0%,
        100% {
            opacity: 1;
        }
        50% {
            opacity: 0.6;
        }
    }

    .recordingIndicator {
        display: flex;
        align-items: center;
        gap: 0.5rem;
    }

    .recordingTime {
        font-size: 0.75rem;
        font-weight: 600;
        font-family: "Courier New", monospace;
    }
</style>
