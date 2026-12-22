# Termolume 0.13 beta • Guida italiana

Progetto indipendente ideato da Giulio Nicolai per Windows x64.

## Guida alla 0.13

1. Chiudi Termolume, conserva una copia della vecchia versione e unisci la nuova cartella a quella originale. Sostituisci i file omonimi, inclusi Termolume.exe, ai/ground.py e ai/species.py. Mantieni i modelli e gli ambienti Python esistenti.
2. Per la prima installazione AI usa Python 3.12 x64 ed esegui Setup-Ground.cmd. Per le ipotesi di specie aggiungi Setup-Species.cmd (circa 224 MB per il modello). Se entrambi funzionavano nella 0.12 non occorre reinstallarli.
3. Apri un file o connettiti al visore. A motore fermo scegli AI → MegaDetector → Adaptive e premi Attiva AI. Il programma parte a 640 px, torna a 640 almeno ogni quattro analisi e usa 320 tra i controlli. Dopo un’immagine a 320 con animali piccoli, punteggi bassi o meno animali, usa 640 per le due analisi successive. Il tracking resta attivo. Fast e Quality mantengono una risoluzione fissa.
4. Premi Area per passare da Mondo (predefinito) a Europa e Nord America. La scelta si salva sul PC. Nessun GPS. Il filtro considera la presenza in almeno uno dei territori inclusi. È approssimativo e può escludere specie introdotte o rare. Per le specie fuori area resta Animale. Anche in Europa possono comparire specie presenti solo in alcuni paesi. Per test senza vincoli usa Mondo.
5. Con SpeciesNet installato il pulsante Specie consente di disattivare o riattivare le ipotesi. La prima riga mostra il nome con ? e la media dei punteggi concordi. La seconda mostra ID e punteggio MD di MegaDetector. Servono due risultati concordi tra gli ultimi tre dello stesso ID negli ultimi 5 secondi, ciascuno almeno al 35%. Il ritaglio minimo è 12 pixel per lato. Le analisi sono locali, una per volta, con almeno 750 ms di pausa per ID. Le ipotesi possono essere errate anche con punteggi alti. Alcuni nomi restano in inglese.
6. Foto e video includono i riquadri disponibili. Il dataset richiede revisione manuale. Premi C, seleziona un riquadro e usa SpeciesNet per confrontare due ritagli senza filtro geografico o temporale. Se vedi ERR consulta Species-live.log nella cartella dei report.

## Velocità e tracking

- Apri AI e scegli MegaDetector. Con AI ferma scegli Fast 320 o Quality 640, poi attivala. Quality è la modalità iniziale. Fast analizza immagini più piccole e può perdere i soggetti lontani. Il test MDV6 usa sempre entrambe le dimensioni, con BASE a 640.
- I riquadri vengono stabilizzati quando si sovrappongono molto. Per 650 ms il programma può recuperare un ID se ricompare un soggetto della stessa categoria nella stessa zona. Durante una mancata rilevazione non disegna riquadri ipotetici. Due soggetti vicini possono scambiarsi gli ID.

## MegaDetector V6 Compact

Estrai la cartella completa. Con Internet disponibile esegui Setup-Ground.cmd e attendi AI OK. Serve Python 3.12 x64. Per aggiornare in sede, chiudi Termolume, conserva una copia della vecchia versione e unisci la nuova cartella alla precedente mantenendo ai, inclusi i suoi ambienti. Sostituisci i file omonimi.
Apri AI, scegli MegaDetector a motore fermo e premi Attiva AI. Il profilo rileva animali generici, persone e veicoli. Il punteggio non misura la certezza sulla specie. La modalità Quality usa 640 px. Il test confronta anche 320 px. Se trova ai/bambi.pt prova anche BAMBI sulla stessa immagine. Setup-Fauna.cmd serve solo per questo confronto facoltativo, per uso non commerciale.

1. Carica un fotogramma termico senza i comandi del lettore. Premi C e traccia un rettangolo aderente a tutto il corpo dell'animale. Premi Test MDV6.
2. Il report si apre in Blocco note e resta in %USERPROFILE%\Termolume. Riduci a icona Blocco note e usa ‹ e › in Termolume per confrontare le prove. Il bianco indica il riferimento. L'azzurro indica un centro interno alla selezione e l'oro un centro esterno. Senza selezione si considera tutta la scena e si omette CROP.
3. White usa l'originale e Black inverte i valori. BASE usa la chiamata del modello a 640 con soglia 25%. Le altre prove usano l'1%. TEST varia la risoluzione, PAD dimezza la scena su fondo grigio e CROP analizza la selezione con un margine del 30% per lato dove possibile.
4. center conta i centri interni. IoU conta i riquadri con intersezione divisa per unione almeno pari a 0,25. Per ogni specie il report mostra il punteggio migliore tra quelli interni (IN), oppure quello esterno (OUT) se manca IN. Verifica visivamente dove cade ogni riquadro. I punteggi non sono probabilità calibrate.

Chiudi test torna alla revisione. Il test locale non salva il fotogramma, non inserisce proposte nel dataset e lascia invariata la diretta. Può rallentare la CPU. Per gli errori consulta MDV6-error.log.

## Correggi riconoscimento

Premi **C** durante la diretta, su una foto o mentre riproduci un filmato. Puoi anche scegliere **AI → Correggi riconoscimento**. Esci prima dal confronto palette. Funziona anche con AI spenta. L'anteprima si ferma sul fotogramma visualizzato. La sorgente e le registrazioni continuano in background.

1. Seleziona un riquadro con un clic o con le frecce del pannello. Verifica la specie e scegli la vista, ad esempio Laterale.
2. Trascina da un angolo a quello opposto per aggiungere un soggetto. Scegli la categoria per ogni punto interrogativo. Per cambiare i bordi elimina il riquadro e ridisegnalo.
3. Rimuovi i falsi positivi con Elimina o Canc. Indietro o Ctrl+Z annulla l'ultima modifica. Esc scarta la revisione. Se un animale non è identificabile, evita di attribuirgli una specie a caso.
4. Controlla tutti i soggetti, anche se hai disattivato alcuni filtri. Salva ZIP crea un campione sul PC. Se non ci sono riquadri devi confermare che nessuna delle categorie sia presente. Un esempio vuoto insegnerà che nella scena non ci sono soggetti, quindi non usarlo per animali semplicemente ignorati dal modello.

Apri **%USERPROFILE%\Termolume\Dataset** o premi Apri cartella Dataset nell'editor. Ogni ZIP contiene il PNG senza sovrimpressioni aggiunte da Termolume, le coordinate YOLO normalizzate in labels, classes.txt e un JSON in reviews con le previsioni visualizzate e la revisione. Il PNG conserva eventuali simboli e scritte presenti nella sorgente. Gli ID delle classi seguono classes.txt a partire da zero. Le etichette manuali aggiuntive non cambiano il modello installato.

Nessun invio automatico. Se decidi di condividere uno ZIP scegli materiale che puoi ridistribuire e verifica che nel fotogramma non compaiano dati privati. Per le prove da terra preferisci riprese originali e scene diverse. Evita di contare fotogrammi vicini come esempi indipendenti.

## Prova senza visore



1. Prova con il [capriolo a 30 metri ripreso con ZEISS DTI 3/35](https://www.youtube.com/watch?v=vov2gOcyp6I). La specie è indicata dall'autore. Cerca una vista di profilo e ritaglia con Win + Maiusc + S tutta l'immagine termica, senza i controlli del lettore. Torna in Termolume e premi Ctrl + V. Il ritaglio resta in memoria. In alternativa usa Apri file o Ctrl + O per una foto PNG/JPG o un video locale MP4/MOV/M4V/AVI/MKV/WebM. I file vengono riprodotti in ciclo, senza audio, con lato massimo di 1280 pixel.
2. Seleziona MegaDetector, imposta la polarità del filmato e attiva AI. Lascia tutte le categorie selezionate. Il pannello indica FILE e il controllo del visore resta disabilitato. Chiudi file termina la prova. Un cambio sorgente arresta l'AI, quindi riattivala per la prossima immagine.
3. Per cominciare usa il 45%. Annota anche gli animali non rilevati e le specie sbagliate. Prova più scene e includi immagini senza animali. Foto ripetute non sono osservazioni indipendenti. Per il tracking usa un video in movimento. Il modello è stato addestrato su scene aeree e il risultato a terra è incerto.

## Primo avvio

1. Apri PowerShell su Windows 10 o 11 a 64 bit. Per installare FFmpeg, il programma che Termolume usa per leggere e registrare il video, esegui `winget install --id Gyan.FFmpeg -e`. Se WinGet non è disponibile, scarica una [versione Windows di FFmpeg](https://ffmpeg.org/download.html) con libx264 e aggiungi al PATH la cartella che contiene ffmpeg.exe.
2. Chiudi e riapri PowerShell. Esegui `ffmpeg -version` e verifica che compaia il numero di versione.
3. Estrai lo ZIP di Termolume. Chiudi eventuali altre app collegate al visore.
4. Attiva il Wi-Fi del visore e collega il PC alla sua rete, anche se Windows segnala che manca Internet.
5. Avvia Termolume.exe e premi **Connetti**. F11 o doppio clic per ingrandire, Esc per tornare alla finestra.

L’eseguibile è privo di firma digitale. Usa solo la rete locale del tuo visore. Video e comandi viaggiano in chiaro e il video è senza audio.

Il buffer di 50 ms è una coda dopo la decodifica, limitata a 12 fotogrammi. Non misura la latenza totale. Se la diretta scatta prova 100 o 250 ms. Se accumula ritardo prova 0. Gli fps sono quelli decodificati. Max Δ è il maggiore intervallo osservato tra fotogrammi campionati dall'interfaccia, influenzato anche dal carico del PC. I tentativi conteggiano le ripartenze del lettore.

## Fauna e tracking

Il profilo Standard usa Setup-AI.cmd per auto, gatto, cane e persona. MegaDetector richiede solo Setup-Ground.cmd.

Avvia la diretta e apri AI. A motore fermo seleziona MegaDetector, poi Attiva AI. Si usa un solo profilo per volta. Inizia con Bianco caldo e soglia 45%. Prova anche Nero caldo abbinando la selezione del pannello alla palette effettiva. Se l'AI è troppo lenta i riquadri possono sparire. Il pannello mostra i tempi di calcolo. La CPU usa fino a tre thread LiteRT per MegaDetector.

Con AI attiva, foto, video manuali, clip evento e replay conservano direttamente nei pixel i riquadri visibili, la categoria, l'ID e il punteggio. Il replay include le annotazioni solo da quando erano attive. Ferma AI per acquisire immagini pulite. Il filtro rosso e la riduzione del rumore restano locali all'anteprima. Il numero dopo # collega riquadri sovrapposti della stessa categoria tra analisi successive. Può cambiare con occultamenti, movimenti rapidi o incroci. Non identifica in modo permanente un animale.

BAMBI è disponibile solo come confronto diagnostico. Vedi NOTICE.md per fonti e licenze.

## Riconoscimento AI locale · sperimentale

1. Estrai l'intera cartella in una posizione scrivibile. Lascia Termolume.exe accanto a Setup-AI.cmd e alla cartella ai. FFmpeg serve come per la diretta normale.
2. Con Internet disponibile esegui Setup-AI.cmd. Se manca Python 3.12 x64, apri PowerShell e usa `winget install --id Python.Python.3.12 -e --architecture x64`. Riapri il setup. Installa le dipendenze in ai/venv, scarica il modello dal progetto NoxVision e prova un fotogramma vuoto. Attendi **AI OK**. Se sposti la cartella ricrea l'ambiente. Per usare solo il video puoi saltare questa procedura.
3. Connettiti al visore, apri Termolume e avvia la diretta. Parti dalla palette **Bianco caldo**. Premi **AI → Attiva AI**. Il tasto A apre il pannello nella vista normale. La soglia iniziale è 45%. Aumentala se vedi falsi allarmi. Le percentuali sono punteggi del modello, senza calibrazione statistica sul TE425S.
4. Attiva o escludi auto, gatto, cane e persona. In Nero caldo imposta anche Ingresso su Nero caldo per invertire la luminosità localmente. Il pulsante non modifica il visore. Le palette a colori possono peggiorare il risultato.
5. Con **Clip su rilevamento AI** due analisi consecutive della stessa categoria avviano una clip. Non è necessario che sia lo stesso soggetto. Il programma aspetta che quella categoria sparisca e ricompaia per un nuovo evento. Questa funzione sostituisce le clip su movimento mentre è attiva. Le clip hanno il suffisso -ai.mp4.

Il profilo Standard usa la CPU del PC con due thread e fino a circa 5,5 analisi al secondo. I tempi indicati riguardano il processo AI. Se il risultato arriva con più di un secondo di ritardo, viene scartato. Il confronto palette sospende la visualizzazione dei riquadri. Disconnetti chiude il processo. L'AI e la registrazione su evento sono disattivate al primo avvio. In caso di errore, controlla il messaggio del setup oppure %USERPROFILE%\\Termolume\\AI.log. Se il file del modello locale è incompleto, spostalo fuori dalla cartella ai e rilancia il setup.

La procedura richiede Internet per il download iniziale. I fotogrammi passano tra due processi locali. Nessun caricamento di immagini. Il modello non è incluso nello ZIP. Il rilevatore può sbagliare o ignorare soggetti. Non usarlo per decisioni di sicurezza. L'integrazione è stata verificata con un grafo di test a uscite note, senza misure di accuratezza sul visore.

## Opzioni e area di notifica

- **Logo di Termolume**. Riduci a icona per lasciare la diretta in background. Cerca il logo vicino all'orologio o fra le icone nascoste. Clic sinistro per ripristinare, destro per il menu. La X chiude il programma. Le registrazioni proseguono mentre è ridotto a icona.
- **N** attiva la modalità rossa per anteprima e interfaccia. Le immagini salvate mantengono i colori della sorgente.
- **Clip automatiche**. Con il visore fermo e la diretta attiva, apri Opzioni e abilita la funzione. Il rilevatore cerca variazioni locali ripetute della luminosità. Non identifica persone, animali o veicoli. Vibrazioni, cambi di palette e calibrazioni possono generare falsi allarmi. La clip include fino a 5 secondi prima del movimento e circa 10 dopo, se disponibili, a 10 fps senza audio, larghezza massima 640 px. Dopo una clip attende 5 secondi. Controlla lo spazio libero. Disconnetti disattiva la funzione.
- **IP**. Da disconnesso premi l'indirizzo, digita un IPv4 privato e premi Invio. Esc annulla. La sorgente usa sempre la porta 8554 e il percorso /video. I comandi Guide funzionano solo con 192.168.42.1. Cambiare IP rimuove il profilo associato da Termolume.

## Avvio automatico

1. Con la diretta attiva apri **Opzioni → Memorizza rete corrente**. Verifica il nome prima di confermare. In profiles.json vengono salvati nome del profilo Windows e identificativo della scheda, senza password. La lettura del profilo può richiedere l'accesso alla posizione in Windows.
2. Attiva **Auto ON** e riapri Termolume. Con la scheda scollegata, Termolume chiede a Windows di riusare il profilo salvato ogni 10 secondi. Se la scheda è già collegata a un'altra rete, scegli manualmente la rete del visore. Termolume non accende il Wi-Fi del visore. Dopo lo spegnimento completo riattivalo dal menu del TE425S.
3. Senza profilo, Auto controlla solo l'indirizzo locale 192.168.42.2–254 per il TE425S. Altre reti con lo stesso intervallo possono attivare il tentativo. Per un IP personalizzato senza profilo prova direttamente il flusso. Disconnetti interrompe i tentativi. Se resti in attesa, disattiva Auto e prova Connetti sulla rete corretta.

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
