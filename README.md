# SpeakUp

<p align="center">
  <img src="./frontend/svelte/static/logo.png" width="100" alt="SpeakUp Logo">
</p>

<p align="center">
  <strong>Uma plataforma de inteligência artificial para aprender novos idiomas de forma personalizada e contínua.</strong>
</p>

---

## Descrição do Projeto

O **SpeakUp** é um tutor de idiomas inteligente alimentado por IA que acompanha você em sua jornada de fluência. A plataforma analisa seus textos em tempo real, identificando erros gramaticais e de digitação e fornecendo correções instantâneas.

Além disso, o sistema conta com chat adaptativo baseado nos níveis do quadro europeu comum (CEFR), teste de nivelamento automático e a possibilidade de gravar áudio para praticar a fala e conversação.

---

## Funcionalidades

*   **Tutor de IA em Tempo Real:** Correção gramatical instantânea e contextualizada das mensagens digitadas.
*   **Chat Inteligente Adaptativo:** Converse com a IA no idioma de destino. A IA ajusta automaticamente a complexidade e vocabulário ao seu nível de proficiência.
*   **Execução Local com Ollama:** Suporte nativo para executar localmente com **Ollama** via Docker (dev/prod).
*   **Nivelamento Automático:** Questionário rápido de nivelamento (A1 a C1) durante o cadastro para definir o ponto de partida do aprendizado.
*   **Gravação de Voz (Audio Transcription):** Funcionalidade para converter áudio gravado em texto e responder no chat.
*   **Plataforma 100% Gratuita e Ilimitada:** Acesso total a todas as ferramentas de IA sem limites de requisições diárias ou necessidade de assinatura.
*   **Documentação Interativa:** API documentada com Swagger disponível localmente.

---

## Arquitetura de Software

O **SpeakUp** adota uma **arquitetura híbrida**, combinando a divisão clássica em **3 camadas** na aplicação com uma organização orientada a **microsserviços por domínio** no backend:

```mermaid
flowchart TD
    FE["1. Frontend (SvelteKit)"]

    subgraph BE["2. Backend (Go + Gin) — Módulos / Microsserviços"]
        direction LR
        U["User"]
        C["Chat"]
        M["Message"]
        F["Flashcard"]
        AI["AI"]
    end

    DB[("3. Banco de Dados (MongoDB)")]

    FE -->|"HTTP / REST + JWT"| BE
    U --> DB
    C --> DB
    M --> DB
    F --> DB
    AI --> DB
```

### Arquitetura em 3 Camadas
*   **Frontend (`frontend/svelte`):** Camada de apresentação desenvolvida em **SvelteKit**, responsável pela interface do usuário, gerenciamento de sessão, chat, flashcards e interação por voz.
*   **Backend (`backend/go`):** Camada de aplicação e regras de negócio em **Go (Gin)**, responsável por autenticação JWT, segurança (CORS, rate limiting), orquestração das conversas, algoritmo SM-2 e integração com IA.
*   **Banco de Dados (`MongoDB`):** Camada de persistência NoSQL que armazena usuários, conversas, mensagens e flashcards, acessada por meio de repositórios desacoplados (`pkg/repositories`).

### Microsserviços por Domínio no Backend
Dentro do backend, a aplicação é segmentada por domínios independentes, onde cada serviço possui suas próprias **rotas**, **handlers**, **modelos** e **repositórios**:
*   **User:** Cadastro, login, autenticação JWT, perfil, exclusão de conta e recuperação de senha.
*   **Chat:** Criação, listagem, atualização, exclusão de conversas e orquestração de turnos (`SendTurn`).
*   **Message:** Armazenamento, consulta e histórico de mensagens por conversa.
*   **Flashcard:** Gestão de cartões de estudo e cálculo de revisão espaçada (SuperMemo-2).
*   **AI:** Correção gramatical, geração de diálogo adaptativo, tradução, criação de tópicos e integração com o provedor de IA (`pkg/adapters`).

Essa abordagem híbrida une a **simplicidade estrutural** das 3 camadas (Frontend, Backend e Banco de Dados) com a **modularidade e baixo acoplamento** dos microsserviços por domínio no backend.
