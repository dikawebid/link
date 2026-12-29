---
title: "Akal Starter"
description: "Starter pack and guide for running the Akal local AI model ecosystem (LLM, embedding, TTS, all the way to MCU) fully offline without a GPU."
date: "2026-12-29T03:43:38Z"
slug: "akal-starter"
categories: ["AI & LLM"]
tags: ["Offline", "No GPU", "Indonesian", "Self-hosted"]
difficulty: "Intermediate"
lede: "Akal Starter is a companion repo for the Akal model family, a set of lightweight Indonesian-language AI models claimed to run on low-spec devices. It doesn't contain the models themselves; it's a collection of installer scripts (Ollama for Linux/macOS and PowerShell for Windows), GUI guides for beginners (PocketPal AI on phones, LM Studio/Jan.ai on laptops), a local RAG Web UI that can read .txt/.md/.pdf files, C99 port examples for microcontrollers like ESP8266/ESP32/RP2040/STM32, a TTS Web Studio with voice cloning, and a WhatsApp customer service template based on GOWA + Akal-1B. All model weights are downloaded separately from Hugging Face. The README is fairly honest about the limits of the 1B model, and says the scripts are MIT-licensed while the Gemma-based model weights follow the Gemma Terms of Use. The repo is still very new (no official release yet, 17 stars), so it's fair to treat it as an evolving experimental package."
verdict:
  suitable_if: ["You want to try an Indonesian-language LLM that runs fully offline on a laptop or phone without a GPU", "You need simple local RAG for Q&A over personal documents", "You're interested in putting a small language model on a microcontroller (ESP8266/ESP32/RP2040/STM32)", "You want to experiment with Indonesian TTS and voice cloning on CPU"]
  skip_if: ["You need a reliable model for complex math, large coding tasks, or encyclopedic facts without reference documents", "You don't want to deal with the terminal, Python, or dependencies like ffmpeg", "You're looking for a mature, stable project — this repo has no official release yet", "You need commercial support or an SLA"]
pricing:
  free: true
  needs_api_key: false
repo:
  full_name: "luqni/akal-starter"
  url: "https://github.com/luqni/akal-starter"
  homepage: "https://huggingface.co/akal-lm"
  readme_url: "https://github.com/luqni/akal-starter#readme"
  source: "github"
  host: "github.com"
  meta_available: true
  stars: 17
  forks: 5
  created: "2026-12-22T09:44:58Z"
  pushed: "2026-12-28T23:22:58Z"
  latest_release: ""
  language: "C"
  license: "MIT"
  topics: ["llm", "llm-edge-deployment"]
  checked_at: "2026-12-29T03:43:04Z"
facts:
  - {label: "Stars / Forks", value: "17 stars, 5 forks"}
  - {label: "Main language", value: "C"}
  - {label: "License", value: "MIT"}
  - {label: "Topics", value: "llm, llm-edge-deployment"}
  - {label: "Created / last push", value: "22 Dec 2026 / 28 Dec 2026 (per GitHub metadata)"}
  - {label: "Official release", value: "None yet"}
  - {label: "Homepage", value: "https://huggingface.co/akal-lm"}
  - {label: "MCU hardware test claim", value: "The README says Wemos D1 Mini (ESP8266) tested 21/21 = 100% at 18.12 ms @ 160 MHz — this is a project claim, not an independent verification result"}
  - {label: "Local ports used", value: "8000 (Web RAG) and 8010 (Web Studio TTS)"}
  - {label: "Models covered", value: "Akal-1B, Akal-Nano-270M, Akal-Embed-Indo, Akal-Islamic-1B, Akal-MCU, Akal-Voice-ID"}
model: "deepseek-v4-pro"
---

Akal Starter is a companion repo for the Akal model family, a set of lightweight Indonesian-language AI models claimed to run on low-spec devices. It doesn't contain the models themselves; it's a collection of installer scripts (Ollama for Linux/macOS and PowerShell for Windows), GUI guides for beginners (PocketPal AI on phones, LM Studio/Jan.ai on laptops), a local RAG Web UI that can read .txt/.md/.pdf files, C99 port examples for microcontrollers like ESP8266/ESP32/RP2040/STM32, a TTS Web Studio with voice cloning, and a WhatsApp customer service template based on GOWA + Akal-1B. All model weights are downloaded separately from Hugging Face. The README is fairly honest about the limits of the 1B model, and says the scripts are MIT-licensed while the Gemma-based model weights follow the Gemma Terms of Use. The repo is still very new (no official release yet, 17 stars), so it's fair to treat it as an evolving experimental package.

## Who is it for?

- Privacy-conscious users who want AI to stay on their own device
- Developers who want to experiment with edge AI and embedded (C99, ESP32, STM32)
- Small business owners who want automated WhatsApp CS with local data
- Beginners who want to try a local LLM through a GUI without coding

## Key features

- **Automatic Ollama installer** The install.sh (Linux/macOS) and install.ps1 (Windows) scripts check for Ollama, download the selected Akal model, install the chat template, then open a chat session.
- **GUI guide without a terminal** Step-by-step guide for PocketPal AI on Android/iPhone and LM Studio or Jan.ai on Windows/Mac/Linux.
- **Local RAG Web UI** The run_rag.sh / run_rag.ps1 scripts run a web interface at http://localhost:8000 that can read .txt, .md, and .pdf documents; there's also an interactive CLI mode and a Python usage example.
- **Akal-MCU for microcontrollers** Arduino sketch examples for Wemos D1 Mini (ESP8266) and ESP32, plus a portable C99 port for STM32/RP2040/Linux/macOS. The README mentions model sizes of 9.3 KB–481 KB with SRAM requirements of 1.3 KB–132 KB.
- **Akal-Voice-ID TTS & voice cloning** Web Studio at http://localhost:8010 for Indonesian/Islamic TTS and voice cloning from 5–10 second samples, plus a chat panel that connects Akal-1B with voice.
- **WhatsApp CS template** The whatsapp-cs folder contains a CS template based on GOWA + Akal-1B RAG with three adjustments mentioned in the README: a positive anti-false-refusal prompt, query synonym expansion, and language-style post-processing.
- **Automatic model download from Web Studio** The chat panel detects if Akal-1B is missing and offers a download button (~769 MB) to ~/.akal-models, then registers it with Ollama as akal-1b if Ollama is installed.

## Specs and compatibility

| Item | Details |
| --- | --- |
| Repo language | C (primary), with shell/PowerShell scripts and Python components for RAG/voice |
| License | MIT for scripts and documentation; Gemma-based model weights follow the Gemma Terms of Use |
| Akal-1B | File size ~768 MB, needs min. 2 GB free RAM, no GPU |
| Akal-Nano-270M | ~240 MB, min. 1 GB free RAM, for phones or old laptops (2–4 GB RAM) |
| Akal-Embed-Indo | ~119 MB, ~300 MB RAM, for local document search and Q&A |
| Akal-Islamic-1B | ~768 MB, min. 2 GB free RAM |
| Akal-MCU | 9.3 KB–481 KB, SRAM 1.3 KB–132 KB; targets ESP8266, ESP32, RP2040, STM32 |
| Akal-Voice-ID | ~105 MB–500 MB, ~1 GB RAM on CPU |
| Additional dependencies | Ollama (optional), Python for RAG/voice, ffmpeg on PATH for voice cloning, Arduino IDE for MCU sketches |
| Supported LLM backends | OpenAI-compatible endpoint (llama.cpp, LM Studio) via AKAL_LLM_URL, or Ollama via AKAL_OLLAMA_BASE |

> All model size numbers, RAM requirements, and SRAM come from the README table and haven't been independently verified. The claims 'RAM < 1 GB can already run' and '100% offline' are the project's claims. The repo has no official release yet, so there's no version whose stability can be checked.

## Free or paid?

Free. Scripts and documentation are MIT-licensed, models are downloaded free from Hugging Face (akal-lm). No paid API key is mentioned. Note that Gemma-based model weights follow Google's Gemma Terms of Use, so there are separate usage terms outside the repo's MIT license.

## How to install

1. **Clone repo** Get the code from GitHub. You need git, or download the ZIP if that's easier.

   ```sh
   git clone https://github.com/luqni/akal-starter.git && cd akal-starter
   ```

2. **Run the Ollama installer (Linux/macOS)** The installer checks for Ollama, downloads the selected Akal model, installs the chat template, then opens a chat session.

   ```sh
   bash install.sh
   ```

3. **Run the installer (Windows PowerShell)** The Windows version of the same step. Note the ExecutionPolicy Bypass flag — read the script first before running it.

   ```sh
   powershell -ExecutionPolicy Bypass -File install.ps1
   ```

4. **Run the local RAG Web UI** After the model download finishes (the README mentions ~887 MB total for Akal-1B + Akal-Embed-Indo), open http://localhost:8000. There's also a CLI mode with the --cli flag.

   ```sh
   cd web-rag && bash run_rag.sh
   ```

5. **Run the TTS & voice cloning Web Studio** Opens the studio at http://localhost:8010. Make sure ffmpeg is on PATH if you want to use voice cloning.

   ```sh
   cd voice && bash run_voice.sh
   ```

6. **Try the Akal-MCU examples** For ESP8266/ESP32, open the .ino file in Arduino IDE. For the portable C99 port (STM32, RP2040, Linux/macOS), run the demo script.

   ```sh
   cd mcu/c99_portable_example && bash run_c99_demo.sh
   ```

7. **Run the WhatsApp CS template** CS template based on GOWA + Akal-1B RAG. Follow the guide in guides/PANDUAN_CS_WHATSAPP.md before using it on a production number.

   ```sh
   cd whatsapp-cs && bash start.sh
   ```

## Pros and cons

### Pros {.plus}

- All components in one repo: installer, GUI guides, RAG, MCU, TTS, and WhatsApp CS template
- Focus on Indonesian, including Islamic variants and TTS
- A complete usage path from no-terminal options to touching C99 on microcontrollers
- README is honest about the limits of the 1B model, doesn't claim capabilities beyond that
- MIT scripts and free models, no paid API key

### Cons {.minus}

- No official release yet and the repo is very young (17 stars, 5 forks), so APIs and folder structure may still change
- Many steps depend on shell/PowerShell scripts and Python — not truly 'no terminal' except through third-party GUI paths
- Voice cloning needs ffmpeg, which has to be installed manually
- 1B model quality is limited for math, large coding tasks, and facts without reference documents (acknowledged in the README itself)
- The README section numbering has two 'Cara 5' entries, a sign the document is still being cleaned up
- Model weights are not covered by the repo's MIT license; there's a Gemma Terms of Use to read

## Security notes

- The '100% offline' claim makes sense for local inference, but the installation process still downloads models from Hugging Face and the Ollama installer — make sure you trust the source.
- The PowerShell script is run with -ExecutionPolicy Bypass; you should read install.ps1 before executing it.
- The RAG Web UI and TTS Web Studio run on localhost (ports 8000 and 8010). Don't expose them to a public network without authentication.
- 5-second voice cloning can be misused to imitate other people's voices. Make sure you have permission from the voice owner and follow applicable rules.
- The WhatsApp CS template connects to WhatsApp via GOWA; credentials and WhatsApp sessions need to be kept secure, and customer messages will be processed by this system.
- Models are downloaded to local folders like ~/.akal-models; check folder permissions if the machine is shared.

## Alternatives

- **Ollama** Local LLM runtime used by Akal Starter as its backend. More general and mature, but doesn't provide the RAG, MCU, or TTS package this repo does.
- **LM Studio** GUI app for running GGUF models on a laptop. Mentioned in the README as the no-terminal path, but it has no embedded or WhatsApp CS components.
- **Jan.ai** Open-source desktop GUI alternative also recommended in the Akal Starter guide.
- **PocketPal AI** Phone app for running local models on Android/iPhone; used in the Akal Starter guide for mobile devices.
- **llama.cpp** Inference backend compatible with the OpenAI endpoint in Akal's Web Studio. Lower-level, without a guide package.

## Bottom line

Akal Starter is interesting because it gathers almost everything needed for local Indonesian-language AI in one repo: Ollama installer, GUI guides, document RAG, C99 ports for microcontrollers, TTS with voice cloning, all the way to a WhatsApp CS template. Keep in mind this isn't a new model and isn't a mature framework — the repo is a few days old, has no official release, and its final quality depends heavily on the Akal models downloaded from Hugging Face. If you're the type who likes to experiment and is comfortable with the terminal, this is a package worth trying, especially for local RAG and edge AI experiments. If you need something stable for production, wait until the repo matures or prepare a fallback to regular Ollama/LM Studio.

## FAQ

### Can it really run without a GPU?

The README claims all models can run on CPU, even saying RAM under 1 GB is enough for the smallest model. That's the project's claim and hasn't been independently verified; exact speed isn't stated for each model.

### Does this repo contain the models?

No. The repo contains scripts, guides, and code examples. Model weights are downloaded from Hugging Face (huggingface.co/akal-lm), and Web Studio even provides an automatic download button for Akal-1B (~769 MB).

### What about the license?

Scripts and documentation are MIT-licensed. Gemma-based model weights follow Google's Gemma Terms of Use, so two sets of terms apply.

### What's the difference between Akal-1B and Akal-Nano-270M?

Akal-1B is ~768 MB with a min. 2 GB free RAM requirement and is recommended for standard laptops/PCs. Akal-Nano-270M is ~240 MB with min. 1 GB free RAM, aimed at phones or old laptops with 2–4 GB RAM.

### Can it actually be used for WhatsApp CS?

The repo provides a template in the whatsapp-cs folder based on GOWA + Akal-1B RAG, complete with a guide. But the README itself warns that the 1B model can be wrong, so it's best to test it first and not use it blindly for important questions.

### Why are there two numbered 'Cara 5' sections in the README?

They really are in the README: one for Akal-Voice-ID and another for WhatsApp CS. It looks like just a numbering mistake, not a missing feature.
