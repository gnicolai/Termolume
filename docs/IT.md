# Termolume 0.5 alpha • Guida italiana

Progetto indipendente ideato da Giulio Nicolai per Windows x64.

## Primo avvio

1. Apri PowerShell su Windows 10 o 11 a 64 bit. Per installare FFmpeg, il programma che Termolume usa per leggere e registrare il video, esegui `winget install --id Gyan.FFmpeg -e`. Se WinGet non è disponibile, scarica una [versione Windows di FFmpeg](https://ffmpeg.org/download.html) con libx264 e aggiungi al PATH la cartella che contiene ffmpeg.exe.
2. Chiudi e riapri PowerShell. Esegui `ffmpeg -version` e verifica che compaia il numero di versione.
3. Estrai lo ZIP di Termolume. Chiudi eventuali altre app collegate al visore.
4. Attiva il Wi-Fi del visore e collega il PC alla sua rete, anche se Windows segnala che manca Internet.
5. Avvia Termolume.exe e premi **Connetti**. F11 o doppio clic per ingrandire, Esc per tornare alla finestra.

L’eseguibile è privo di firma digitale. Usa solo la rete locale del tuo visore. Video e comandi viaggiano in chiaro e il video è senza audio.

Il buffer di 50 ms è una coda dopo la decodifica, limitata a 12 fotogrammi. Non misura la latenza totale. Se la diretta scatta prova 100 o 250 ms. Se accumula ritardo prova 0. Gli fps sono quelli decodificati. Max Δ è il maggiore intervallo osservato tra fotogrammi campionati dall'interfaccia, influenzato anche dal carico del PC. I tentativi conteggiano le ripartenze del lettore.

## Visore
Usa **Aggiorna dati** per una lettura manuale di batteria e regolazioni. Dopo 60 secondi i dati scadono. «n.d.» significa che manca una risposta riconoscibile. Il valore al centro è quello scelto sul PC. «Letto» indica il valore restituito dal firmware alla richiesta precedente. Aggiorna dopo ogni modifica per confrontarli.
**Attiva comandi** consente l'invio. I pulsanti + e − preparano il valore. Solo **Invia** modifica il visore. Verifica l'effetto nell'oculare, anche in caso di HTTP 200. Annota l'impostazione di partenza e ripristinala se necessario. La palette Ambra non ha un identificativo confermato.

## Studio
- Replay spento all'avvio. Seleziona 30, 60 o 120 secondi prima dell'evento. Salva replay esporta il periodo disponibile in MP4 a 10 fps, larghezza massima 640 pixel. Il limite di 96 MiB può ridurre la durata. Cambiare finestra, disconnettersi o riavviare il flusso azzera la memoria. Salva prima di uscire.
- Confronta congela l'anteprima in sei simulazioni locali. Per una lettura intuitiva parti dal bianco caldo. Il risultato deriva dalla luminosità visibile, senza dati radiometrici. Esc o Chiudi confronto per tornare alla diretta. Il filtro antirumore agisce solo sull'anteprima. Foto, filmato e replay usano il video in arrivo anche durante il confronto.
- Per creare un profilo scegli i quattro valori del visore, il buffer e il filtro, poi seleziona 01, 02 o 03 e Salva. Sovrascrivi lo slot scelto. Carica modifica le scelte locali. Invia le sole regolazioni desiderate una alla volta.

## Archivio
Foto PNG salva la risoluzione ricevuta. Registra MP4 crea una clip H.264 senza audio a 25 fps, con possibili fotogrammi saltati o ripetuti. Stop finalizza il file. Se il segnale cade, la clip termina e la diretta riparte automaticamente. Avvia di nuovo la registrazione a mano.
In Archivio premi Aggiorna e scegli un file per aprirlo nel lettore Windows. Foto, filmati, report e profiles.json sono in %USERPROFILE%\Termolume. Apri cartella per gestirli. Il programma non cancella le vecchie registrazioni.

## Assistenza
Se manca l'immagine verifica Wi-Fi, batteria e FFmpeg. Disconnetti prima di provare in VLC l'indirizzo rtsp://192.168.42.1:8554/video. Usa Esporta report e leggi il TXT prima di condividerlo su [GitHub](https://github.com/gnicolai/Termolume/issues/new/choose). Indica modello, firmware, versione Windows e operazioni eseguite. Evita credenziali, seriali e immagini private. L'app non carica i file.
