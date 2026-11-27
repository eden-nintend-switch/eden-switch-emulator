# eden-switch-emulator

Switch emulation profile (`git.eden-emu.dev` lineage) tuned for Vulkan async pipeline compilation, Snapdragon Turnip driver overrides, and direct compressed container loading.

<p align="center">
<img width="192" height="192" alt="images1" src="https://github.com/user-attachments/assets/c49f8882-7bf0-4b68-9c28-bd4141bf3582" />

<img width="640" height="360" alt="images2" src="https://github.com/user-attachments/assets/5567e2a2-9eb7-4b54-b09d-f33c9afe495c" />
<img width="1440" height="1173" alt="images3" src="https://github.com/user-attachments/assets/0cc3910f-1ee4-4e61-b0ca-110ce84ab343" />

## Storage & Turnip Stack

Reads lossless `NSZ` and `XCZ` containers directly alongside `NSP`/`XCI` dumps, aligns Adreno Turnip drivers for mobile/handheld chips, and guards Arrow Lake / 12th-gen Intel hybrid CPUs against `MK8DX` thread stalls.
<img width="640" height="312" alt="images5" src="https://github.com/user-attachments/assets/3f23c5ad-bc7f-4cc6-a51e-f4508783b134" />
<img width="920" height="430" alt="images6" src="https://github.com/user-attachments/assets/2d92ebf2-3681-4743-98c3-453ad1be5b69" />
<img width="1464" height="872" alt="images7" src="https://github.com/user-attachments/assets/c3ec4486-1c1e-4176-97b6-60a50042dd0d" />

## Key Directories & Go Inspector

Supply `prod.keys` and system firmware dumped from your own console. Run `go run ./cmd/nsp-inspect <dump.nsp>` to verify `PFS0` header counts locally; handheld FSR defaults live in `configs/turnip_deck.ini`.

<p align="center">
<img width="739" height="415" alt="images4" src="https://github.com/user-attachments/assets/e6f1740a-7f4e-4b61-9dde-cab638891110" />
<img width="739" height="415" alt="images8" src="https://github.com/user-attachments/assets/2757056e-b785-4e12-af5b-98a455e69f81" />

</p>
