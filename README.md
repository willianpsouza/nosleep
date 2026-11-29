# nosleep

Impede o Windows de **suspender por inatividade** enquanto estiver rodando —
para notebooks que servem de estação/servidor (SSH no WSL, Docker, túneis).

Go puro (só stdlib), um `.exe` de ~2 MB sem janela, sem instalar nada.

```
nosleep.exe               segura sempre
nosleep.exe --ac-only     só na tomada (na bateria deixa suspender)
nosleep.exe --display     mantém a tela ligada também
nosleep.exe --interval 1m intervalo de checagem da energia (padrão 30s)
nosleep.exe --log ""      loga no stderr em vez do arquivo
```

## Como funciona

Chama `SetThreadExecutionState(ES_CONTINUOUS | ES_SYSTEM_REQUIRED)` — o mesmo
pedido que players de vídeo e instaladores usam. Enquanto o processo vive, o
Windows não entra em suspensão por timeout; ao encerrar, o pedido some sozinho.

- **Uma instância só** (mutex nomeado `Local\nosleep-willian`): rodar de novo não duplica.
- **`--ac-only`**: lê `GetSystemPowerStatus` a cada intervalo e solta o pedido
  na bateria. Fonte desconhecida conta como tomada (*fail open*: melhor ficar acordado).
- **Log** em `%LOCALAPPDATA%\nosleep\nosleep.log` (início, mudanças tomada↔bateria, encerramento).

Para conferir (PowerShell como admin):

```powershell
powercfg /requests
# SYSTEM:
# [PROCESS] \Device\...\nosleep.exe
```

### O que ele **não** faz

- Não impede a suspensão por **fechar a tampa** ou pelo **botão de energia** —
  isso é ação de energia (`powercfg` → `LIDACTION`), não pedido de execução.
- Não muda nenhuma configuração do sistema: parou o processo, tudo volta ao normal.

## Build

Compila de qualquer SO (inclusive do WSL), sem Go no Windows:

```bash
make test      # testes da política (rodam em Linux também)
make build     # dist/nosleep.exe (GOOS=windows, sem console)
make install   # copia para %LOCALAPPDATA%\Programs\nosleep (a partir do WSL)
```

## Iniciar no login

Tarefa agendada (PowerShell como admin), reinicia sozinha se cair:

```powershell
$user = "$env:USERDOMAIN\$env:USERNAME"
$exe  = "$env:LOCALAPPDATA\Programs\nosleep\nosleep.exe"
Register-ScheduledTask -TaskName nosleep `
  -Action   (New-ScheduledTaskAction -Execute $exe) `
  -Trigger  (New-ScheduledTaskTrigger -AtLogOn -User $user) `
  -Settings (New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
             -ExecutionTimeLimit ([TimeSpan]::Zero) -RestartCount 999 `
             -RestartInterval (New-TimeSpan -Minutes 1) -MultipleInstances IgnoreNew) `
  -Principal (New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Limited)
```

Remover: `Unregister-ScheduledTask nosleep`.

## Estrutura

```
main_windows.go   flags, log, loop de checagem (thread travada: o pedido vale por thread)
power_windows.go  syscalls: SetThreadExecutionState, GetSystemPowerStatus, CreateMutexW
policy.go         decisão segurar/liberar (pura, testável em qualquer SO)
main_other.go     stub p/ não-Windows (permite go test no Linux)
```
