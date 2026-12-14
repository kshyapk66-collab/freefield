Freefield Setup — kaise chalaye
==============================

1. Freefield-Setup.exe chalao, install karo. Desktop par shortcut ban jayega.
2. Freefield shortcut double-click karo.
   - Docker Desktop nahi hai to app khud winget se install karne ko puchega.
     Install ke baad PC restart mange to kar do, Docker Desktop ek baar khol
     ke terms accept karo, phir Freefield dobara chalao.
   - Pehli baar ~4.5 GB image download hoga, phir studio ke andar models
     download honge (default packs ~22.9 GB). Progress studio me dikhega.
3. Studio browser me khulega: http://127.0.0.1:3000
   Kisi model ko Hugging Face token chahiye hoga to studio ka Models panel
   khud mangega — token wahi daalna hai.
4. Band karna ho to launcher window me Enter dabao. Models aur history
   Docker volume "freefield" me safe rehte hain.

Zaroori sach (GPU):
- Freefield ke zyadaatar apps ko 24 GB VRAM wala NVIDIA card chahiye
  (RTX 20 series ya naya, CUDA 13 driver 580+).
- GTX 1660 Super (6 GB) par sirf kuch halke apps chal sakte hain,
  bade video apps fail honge. Bade apps ke liye RunPod/Vast.ai par
  ek click me chalao: https://github.com/neuregex/freefield#one-click-on-runpod-or-vastai
- Docker Desktop ka disk SSD par rakho, warna model load me minutes lagenge.

Uninstall: Windows Settings > Apps > Freefield.
Models bhi hatane hon to: docker volume rm freefield
