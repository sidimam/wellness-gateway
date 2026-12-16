/* Tema (sistema/chiaro/scuro) e lingua della web UI. Traduzione del DOM: le chiavi sono i testi italiani. */
(function () {
  const T = {
    // navigazione
    'Prenotazioni': ['Bookings', 'Reservas', 'Réservations', 'Buchungen'],
    'Lezioni': ['Classes', 'Clases', 'Cours', 'Kurse'],
    'Profili': ['Profiles', 'Perfiles', 'Profils', 'Profile'],
    'Impostazioni': ['Settings', 'Ajustes', 'Réglages', 'Einstellungen'],
    'Registro': ['Log', 'Registro', 'Journal', 'Protokoll'],
    'Stato del registro': ['Log status', 'Estado del registro', 'État du journal', 'Protokollstatus'],
    'Nessun avviso né errore': ['No warnings or errors', 'Sin avisos ni errores', 'Aucun avertissement ni erreur', 'Keine Warnungen oder Fehler'],
    'Da dove vengono questi dati': ['Where this data comes from', 'De dónde vienen estos datos', 'D\'où viennent ces données', 'Woher diese Daten stammen'],
    'Esci': ['Sign out', 'Salir', 'Déconnexion', 'Abmelden'],
    'Sistema': ['System', 'Sistema', 'Système', 'System'], 'Chiaro': ['Light', 'Claro', 'Clair', 'Hell'], 'Scuro': ['Dark', 'Oscuro', 'Sombre', 'Dunkel'],
    'Tema': ['Theme', 'Tema', 'Thème', 'Design'], 'Lingua': ['Language', 'Idioma', 'Langue', 'Sprache'],
    // walkthrough
    'Benvenuto in Wellness Gateway': ['Welcome to Wellness Gateway', 'Bienvenido a Wellness Gateway', 'Bienvenue dans Wellness Gateway', 'Willkommen bei Wellness Gateway'],
    "Questo container prenota da solo le lezioni Technogym mywellness per tutta la famiglia: all'apertura delle prenotazioni e, se una classe è piena, appena si libera un posto (osservazione continua). L'app iPhone Wellness Booking serve per scegliere cosa prenotare e ricevere le notifiche.": ['This container books Technogym mywellness classes for the whole family on its own: when booking opens and, if a class is full, as soon as a spot frees up (continuous watching). The Wellness Booking iPhone app is for choosing what to book and receiving notifications.', 'Este contenedor reserva solo las clases Technogym mywellness para toda la familia: al abrir las reservas y, si una clase está llena, en cuanto se libera una plaza (observación continua). La app de iPhone Wellness Booking sirve para elegir qué reservar y recibir notificaciones.', 'Ce conteneur réserve seul les cours Technogym mywellness pour toute la famille : à l\'ouverture des réservations et, si un cours est complet, dès qu\'une place se libère (observation continue). L\'app iPhone Wellness Booking sert à choisir quoi réserver et recevoir les notifications.', 'Dieser Container bucht die Technogym-mywellness-Kurse für die ganze Familie selbst: bei Öffnung der Buchung und, wenn ein Kurs voll ist, sobald ein Platz frei wird (ständige Beobachtung). Die iPhone-App Wellness Booking dient zur Auswahl und für Mitteilungen.'],
    'Quattro passi: amministratore → profili mywellness → notifiche push → app.': ['Four steps: administrator → mywellness profiles → push notifications → app.', 'Cuatro pasos: administrador → perfiles mywellness → notificaciones push → app.', 'Quatre étapes : administrateur → profils mywellness → notifications push → app.', 'Vier Schritte: Administrator → mywellness-Profile → Push-Mitteilungen → App.'],
    'Inizia': ['Start', 'Empezar', 'Commencer', 'Los geht\'s'],
    '1 · Amministratore': ['1 · Administrator', '1 · Administrador', '1 · Administrateur', '1 · Administrator'],
    "L'utente con cui entrerai nella web UI e nell'app. Potrai aggiungere gli altri familiari dopo.": ['The user you will sign in with on the web UI and in the app. You can add the other family members later.', 'El usuario con el que entrarás en la web y en la app. Podrás añadir a los demás familiares después.', 'L\'utilisateur avec lequel vous vous connecterez à l\'interface web et à l\'app. Vous pourrez ajouter les autres membres ensuite.', 'Der Benutzer, mit dem du dich in der Web-UI und der App anmeldest. Die anderen Familienmitglieder kannst du später hinzufügen.'],
    'Nome utente': ['Username', 'Nombre de usuario', 'Nom d\'utilisateur', 'Benutzername'],
    'Nome visualizzato': ['Display name', 'Nombre visible', 'Nom affiché', 'Anzeigename'],
    'Password (almeno 6 caratteri)': ['Password (at least 6 characters)', 'Contraseña (mínimo 6 caracteres)', 'Mot de passe (au moins 6 caractères)', 'Passwort (mindestens 6 Zeichen)'],
    'Il tuo account mywellness': ['Your mywellness account', 'Tu cuenta mywellness', 'Votre compte mywellness', 'Dein mywellness-Konto'],
    '(opzionale, puoi farlo dopo)': ['(optional, you can do it later)', '(opcional, puedes hacerlo después)', '(facultatif, possible plus tard)', '(optional, geht auch später)'],
    'Se anche tu prenoti al centro, inserisci qui le tue credenziali Technogym mywellness: diventano il tuo profilo personale.': ['If you book at the club too, enter your Technogym mywellness credentials here: they become your personal profile.', 'Si tú también reservas en el centro, introduce aquí tus credenciales Technogym mywellness: serán tu perfil personal.', 'Si vous réservez aussi au club, saisissez ici vos identifiants Technogym mywellness : ils deviennent votre profil personnel.', 'Wenn auch du im Studio buchst, gib hier deine Technogym-mywellness-Zugangsdaten ein: sie werden dein persönliches Profil.'],
    'Email mywellness': ['mywellness email', 'Correo mywellness', 'E-mail mywellness', 'mywellness-E-Mail'],
    'Password mywellness': ['mywellness password', 'Contraseña mywellness', 'Mot de passe mywellness', 'mywellness-Passwort'],
    'Centro (URL widget)': ['Club (widget URL)', 'Centro (URL del widget)', 'Club (URL du widget)', 'Studio (Widget-URL)'],
    'Crea amministratore': ['Create administrator', 'Crear administrador', 'Créer l\'administrateur', 'Administrator anlegen'],
    '2 · Profili mywellness': ['2 · mywellness profiles', '2 · Perfiles mywellness', '2 · Profils mywellness', '2 · mywellness-Profile'],
    'Ogni profilo è un account Technogym mywellness (email e password con cui si prenota al centro). Le password restano cifrate sul NAS; il gateway fa il login e rinnova la sessione da solo. Puoi aggiungerne altri dopo da "Profili".': ['Each profile is a Technogym mywellness account (the email and password used to book at the club). Passwords stay encrypted on the NAS; the gateway logs in and renews the session on its own. You can add more later under "Profiles".', 'Cada perfil es una cuenta Technogym mywellness (correo y contraseña con los que se reserva en el centro). Las contraseñas quedan cifradas en el NAS; el gateway inicia sesión y la renueva solo. Puedes añadir más después en "Perfiles".', 'Chaque profil est un compte Technogym mywellness (e-mail et mot de passe utilisés pour réserver au club). Les mots de passe restent chiffrés sur le NAS ; le gateway se connecte et renouvelle la session seul. Vous pourrez en ajouter d\'autres dans « Profils ».', 'Jedes Profil ist ein Technogym-mywellness-Konto (E-Mail und Passwort fürs Buchen im Studio). Passwörter bleiben verschlüsselt auf dem NAS; das Gateway meldet sich an und erneuert die Sitzung selbst. Weitere kannst du später unter „Profile“ hinzufügen.'],
    'Aggiungi profilo': ['Add profile', 'Añadir perfil', 'Ajouter un profil', 'Profil hinzufügen'],
    'Avanti': ['Next', 'Siguiente', 'Suivant', 'Weiter'],
    '3 · Notifiche push': ['3 · Push notifications', '3 · Notificaciones push', '3 · Notifications push', '3 · Push-Mitteilungen'],
    'La chiave APNs si crea su developer.apple.com → Keys → "+" → Apple Push Notifications service.': ['The APNs key is created at developer.apple.com → Keys → "+" → Apple Push Notifications service.', 'La clave APNs se crea en developer.apple.com → Keys → "+" → Apple Push Notifications service.', 'La clé APNs se crée sur developer.apple.com → Keys → « + » → Apple Push Notifications service.', 'Der APNs-Schlüssel wird unter developer.apple.com → Keys → „+“ → Apple Push Notifications service erstellt.'],
    "4 · Collega l'app": ['4 · Connect the app', '4 · Conecta la app', '4 · Connecter l\'app', '4 · App verbinden'],
    'Indirizzo': ['Address', 'Dirección', 'Adresse', 'Adresse'], 'Utente': ['User', 'Usuario', 'Utilisateur', 'Benutzer'],
    'quello creato al passo 1 (o un familiare)': ['the one created in step 1 (or a family member)', 'el creado en el paso 1 (o un familiar)', 'celui créé à l\'étape 1 (ou un membre de la famille)', 'der in Schritt 1 erstellte (oder ein Familienmitglied)'],
    'Da casa puoi usare anche l\'indirizzo LAN del NAS. Fuori casa serve il tunnel Cloudflare (es. booking.manieridimambro.it).': ['At home you can also use the NAS LAN address. Away from home you need the Cloudflare tunnel (e.g. booking.manieridimambro.it).', 'En casa también puedes usar la dirección LAN del NAS. Fuera de casa hace falta el túnel de Cloudflare (p. ej. booking.manieridimambro.it).', 'À la maison vous pouvez aussi utiliser l\'adresse LAN du NAS. À l\'extérieur il faut le tunnel Cloudflare (ex. booking.manieridimambro.it).', 'Zu Hause kannst du auch die LAN-Adresse des NAS nutzen. Unterwegs brauchst du den Cloudflare-Tunnel (z. B. booking.manieridimambro.it).'],
    'Vai al pannello': ['Go to the dashboard', 'Ir al panel', 'Aller au tableau de bord', 'Zum Dashboard'],
    // login
    'Accedi': ['Sign in', 'Iniciar sesión', 'Connexion', 'Anmelden'], 'Entra': ['Enter', 'Entrar', 'Entrer', 'Los'],
    // profili (form)
    'Etichetta (es. Daniela)': ['Label (e.g. Daniela)', 'Etiqueta (p. ej. Daniela)', 'Libellé (ex. Daniela)', 'Bezeichnung (z. B. Daniela)'],
    'Massimo prenotazioni attive': ['Max active bookings', 'Máximo de reservas activas', 'Réservations actives max', 'Max. aktive Buchungen'],
    'Visibilità': ['Visibility', 'Visibilidad', 'Visibilité', 'Sichtbarkeit'],
    'Famiglia (tutti gli utenti)': ['Family (all users)', 'Familia (todos los usuarios)', 'Famille (tous les utilisateurs)', 'Familie (alle Benutzer)'],
    'Solo io': ['Only me', 'Solo yo', 'Moi seulement', 'Nur ich'],
    'Di chi è': ['Whose is it', 'De quién es', 'À qui est-il', 'Wem gehört es'],
    'È il mio account mywellness': ['It is my mywellness account', 'Es mi cuenta mywellness', 'C\'est mon compte mywellness', 'Es ist mein mywellness-Konto'],
    'Di un familiare senza utente': ['A family member without a user', 'De un familiar sin usuario', 'D\'un membre de la famille sans utilisateur', 'Ein Familienmitglied ohne Benutzer'],
    'Verifica login mywellness…': ['Checking mywellness login…', 'Verificando el login de mywellness…', 'Vérification de la connexion mywellness…', 'Prüfe mywellness-Anmeldung…'],
    'Profilo aggiunto e verificato.': ['Profile added and verified.', 'Perfil añadido y verificado.', 'Profil ajouté et vérifié.', 'Profil hinzugefügt und geprüft.'],
    'Profili mywellness': ['mywellness profiles', 'Perfiles mywellness', 'Profils mywellness', 'mywellness-Profile'],
    'Aggiungi e verifica': ['Add and verify', 'Añadir y verificar', 'Ajouter et vérifier', 'Hinzufügen und prüfen'],
    'Etichetta': ['Label', 'Etiqueta', 'Libellé', 'Bezeichnung'], 'Account': ['Account', 'Cuenta', 'Compte', 'Konto'], 'Centro': ['Club', 'Centro', 'Club', 'Studio'],
    'Max': ['Max', 'Máx', 'Max', 'Max'], 'Attive': ['Active', 'Activas', 'Actives', 'Aktiv'], 'Login': ['Login', 'Login', 'Connexion', 'Login'],
    'Rifai login': ['Log in again', 'Repetir login', 'Se reconnecter', 'Erneut anmelden'], 'Rimuovi': ['Remove', 'Eliminar', 'Supprimer', 'Entfernen'],
    'Nessun profilo.': ['No profiles.', 'Ningún perfil.', 'Aucun profil.', 'Keine Profile.'],
    'Utenti del gateway': ['Gateway users', 'Usuarios del gateway', 'Utilisateurs du gateway', 'Gateway-Benutzer'],
    "Ogni utente entra nell'app con il suo nome utente. Se ha un account mywellness, inseriscilo qui sotto: diventa il suo profilo personale (visibile alla famiglia).": ['Each user signs in to the app with their own username. If they have a mywellness account, enter it below: it becomes their personal profile (visible to the family).', 'Cada usuario entra en la app con su nombre de usuario. Si tiene cuenta mywellness, introdúcela abajo: será su perfil personal (visible para la familia).', 'Chaque utilisateur se connecte à l\'app avec son nom d\'utilisateur. S\'il a un compte mywellness, saisissez-le ci-dessous : il devient son profil personnel (visible par la famille).', 'Jeder Benutzer meldet sich in der App mit seinem Benutzernamen an. Hat er ein mywellness-Konto, trag es unten ein: es wird sein persönliches Profil (für die Familie sichtbar).'],
    'Nome': ['Name', 'Nombre', 'Nom', 'Name'], 'Password gateway': ['Gateway password', 'Contraseña del gateway', 'Mot de passe du gateway', 'Gateway-Passwort'],
    'Ruolo': ['Role', 'Rol', 'Rôle', 'Rolle'], 'Amministratore': ['Administrator', 'Administrador', 'Administrateur', 'Administrator'],
    'Email mywellness (opzionale)': ['mywellness email (optional)', 'Correo mywellness (opcional)', 'E-mail mywellness (facultatif)', 'mywellness-E-Mail (optional)'],
    'Aggiungi utente': ['Add user', 'Añadir usuario', 'Ajouter un utilisateur', 'Benutzer hinzufügen'],
    'Elimina': ['Delete', 'Eliminar', 'Supprimer', 'Löschen'], 'admin': ['admin', 'admin', 'admin', 'Admin'], 'utente': ['user', 'usuario', 'utilisateur', 'Benutzer'],
    'Creazione in corso…': ['Creating…', 'Creando…', 'Création…', 'Wird erstellt…'],
    // prenotazioni
    'Aggiorna': ['Refresh', 'Actualizar', 'Actualiser', 'Aktualisieren'],
    'Lezioni seguite': ['Tracked classes', 'Clases seguidas', 'Cours suivis', 'Verfolgte Kurse'],
    'Prenotate su mywellness': ['Booked on mywellness', 'Reservadas en mywellness', 'Réservés sur mywellness', 'Auf mywellness gebucht'],
    "Tutte le prenotazioni attive del profilo, fatte dal gateway o dall'app/sito Technogym. Da qui puoi disdire.": ['All active bookings of the profile, made by the gateway or in the Technogym app/website. You can cancel from here.', 'Todas las reservas activas del perfil, hechas por el gateway o en la app/web de Technogym. Desde aquí puedes anular.', 'Toutes les réservations actives du profil, faites par le gateway ou dans l\'app/le site Technogym. Vous pouvez annuler d\'ici.', 'Alle aktiven Buchungen des Profils, vom Gateway oder in der Technogym-App/Website gemacht. Hier kannst du stornieren.'],
    'Ultime attività': ['Latest activity', 'Últimas actividades', 'Dernières activités', 'Letzte Aktivitäten'],
    'Registro completo →': ['Full log →', 'Registro completo →', 'Journal complet →', 'Vollständiges Protokoll →'],
    'Nessuna lezione seguita: vai in Lezioni.': ['No tracked classes: go to Classes.', 'Ninguna clase seguida: ve a Clases.', 'Aucun cours suivi : allez dans Cours.', 'Keine verfolgten Kurse: gehe zu Kurse.'],
    'Nessuna prenotazione attiva.': ['No active bookings.', 'Ninguna reserva activa.', 'Aucune réservation active.', 'Keine aktiven Buchungen.'],
    'Nessuna attività per questo profilo.': ['No activity for this profile.', 'Sin actividad para este perfil.', 'Aucune activité pour ce profil.', 'Keine Aktivität für dieses Profil.'],
    'Prenotata dal gateway': ['Booked by the gateway', 'Reservada por el gateway', 'Réservé par le gateway', 'Vom Gateway gebucht'],
    'Prenotata da mywellness (app/web)': ['Booked on mywellness (app/web)', 'Reservada en mywellness (app/web)', 'Réservé sur mywellness (app/web)', 'Auf mywellness gebucht (App/Web)'],
    'Disdici': ['Cancel', 'Anular', 'Annuler', 'Stornieren'], 'Riprova': ['Retry', 'Reintentar', 'Réessayer', 'Erneut'], 'Stop ricorrenza': ['Stop recurrence', 'Detener repetición', 'Arrêter la récurrence', 'Wiederholung beenden'],
    'Disdire la prenotazione su mywellness?': ['Cancel the booking on mywellness?', '¿Anular la reserva en mywellness?', 'Annuler la réservation sur mywellness ?', 'Buchung auf mywellness stornieren?'],
    'Disdetta inviata.': ['Cancellation sent.', 'Anulación enviada.', 'Annulation envoyée.', 'Stornierung gesendet.'],
    'In attesa': ['Waiting', 'En espera', 'En attente', 'Wartet'], 'Prenotazione in corso': ['Booking in progress', 'Reserva en curso', 'Réservation en cours', 'Buchung läuft'],
    'Osservazione: piena': ['Watching: full', 'Observación: llena', 'Observation : complet', 'Beobachtung: voll'], "Lista d'attesa": ['Waiting list', 'Lista de espera', 'Liste d\'attente', 'Warteliste'],
    'Prenotata': ['Booked', 'Reservada', 'Réservé', 'Gebucht'], 'Errore': ['Error', 'Error', 'Erreur', 'Fehler'], 'Scaduta': ['Expired', 'Caducada', 'Expirée', 'Abgelaufen'], 'Disdetta': ['Cancelled', 'Anulada', 'Annulée', 'Storniert'],
    // lezioni
    'Cerca lezione, istruttore, sala': ['Search class, trainer, room', 'Buscar clase, instructor, sala', 'Rechercher cours, coach, salle', 'Kurs, Trainer, Raum suchen'],
    'Prenota questa': ['Book this', 'Reservar esta', 'Réserver celui-ci', 'Diesen buchen'], 'Ogni settimana': ['Every week', 'Cada semana', 'Chaque semaine', 'Jede Woche'],
    "In lista d'attesa": ['On the waiting list', 'En lista de espera', 'En liste d\'attente', 'Auf der Warteliste'], 'Non prenotabile online': ['Not bookable online', 'No reservable en línea', 'Non réservable en ligne', 'Nicht online buchbar'],
    "Piena · lista d'attesa": ['Full · waiting list', 'Llena · lista de espera', 'Complet · liste d\'attente', 'Voll · Warteliste'],
    'Aggiunta alle prenotazioni automatiche.': ['Added to automatic booking.', 'Añadida a las reservas automáticas.', 'Ajouté aux réservations automatiques.', 'Zur automatischen Buchung hinzugefügt.'],
    'Nessuna lezione.': ['No classes.', 'Ninguna clase.', 'Aucun cours.', 'Keine Kurse.'],
    // impostazioni
    "Segui l'orario di apertura comunicato dal centro": ['Follow the opening time reported by the club', 'Seguir la hora de apertura indicada por el centro', 'Suivre l\'heure d\'ouverture indiquée par le club', 'Der vom Studio gemeldeten Öffnungszeit folgen'],
    'Regole di prenotazione (quanti giorni prima apre ogni tipo di lezione)': ['Booking rules (how many days before each kind of class opens)', 'Reglas de reserva (cuántos días antes abre cada tipo de clase)', 'Règles de réservation (combien de jours avant chaque type de cours ouvre)', 'Buchungsregeln (wie viele Tage vorher jede Kursart öffnet)'],
    'Testo nel nome': ['Text in the name', 'Texto en el nombre', 'Texte dans le nom', 'Text im Namen'], 'Giorni prima': ['Days before', 'Días antes', 'Jours avant', 'Tage vorher'], 'Ora': ['Time', 'Hora', 'Heure', 'Uhrzeit'],
    'Lezioni intercettate': ['Matched classes', 'Clases coincidentes', 'Cours concernés', 'Erfasste Kurse'], 'tutte le altre': ['all the others', 'todas las demás', 'tous les autres', 'alle anderen'],
    'nessuna lezione in calendario': ['no class in the schedule', 'ninguna clase en el calendario', 'aucun cours au planning', 'kein Kurs im Kalender'], 'scrivi un testo': ['type a text', 'escribe un texto', 'saisissez un texte', 'Text eingeben'],
    '+ Aggiungi regola': ['+ Add rule', '+ Añadir regla', '+ Ajouter une règle', '+ Regel hinzufügen'],
    'Anticipo (ms)': ['Lead time (ms)', 'Antelación (ms)', 'Avance (ms)', 'Vorlauf (ms)'], "Insisti dopo l'apertura (s)": ['Keep trying after opening (s)', 'Insistir tras la apertura (s)', 'Insister après l\'ouverture (s)', 'Nach Öffnung weiterversuchen (s)'],
    'Osservazione: controlla ogni (s)': ['Watching: check every (s)', 'Observación: comprobar cada (s)', 'Observation : vérifier toutes les (s)', 'Beobachtung: prüfen alle (s)'],
    'Centri Technogym': ['Technogym clubs', 'Centros Technogym', 'Clubs Technogym', 'Technogym-Studios'],
    'Lo stesso account mywellness può essere iscritto a più centri: ogni centro ha il suo calendario, le sue lezioni seguite e il suo limite di prenotazioni. Nell\'app si passa da un centro all\'altro con il menu in alto.': ['The same mywellness account can be a member of several clubs: each club has its own schedule, tracked classes and booking limit. In the app you switch club with the menu at the top.', 'La misma cuenta mywellness puede estar inscrita en varios centros: cada centro tiene su calendario, sus clases seguidas y su límite de reservas. En la app se cambia de centro con el menú superior.', 'Le même compte mywellness peut être inscrit dans plusieurs clubs : chaque club a son planning, ses cours suivis et sa limite de réservations. Dans l\'app, on change de club avec le menu en haut.', 'Dasselbe mywellness-Konto kann in mehreren Studios angemeldet sein: jedes Studio hat seinen Kalender, seine verfolgten Kurse und sein Buchungslimit. In der App wechselt man das Studio über das Menü oben.'],
    'Aggiungi centro (URL widget, es. wellnesstown)': ['Add club (widget URL, e.g. wellnesstown)', 'Añadir centro (URL del widget, p. ej. wellnesstown)', 'Ajouter un club (URL du widget, ex. wellnesstown)', 'Studio hinzufügen (Widget-URL, z. B. wellnesstown)'],
    '+ Aggiungi centro': ['+ Add club', '+ Añadir centro', '+ Ajouter un club', '+ Studio hinzufügen'],
    'Rimuovi centro': ['Remove club', 'Quitar centro', 'Retirer le club', 'Studio entfernen'],
    'Prenotazioni attive': ['Active bookings', 'Reservas activas', 'Réservations actives', 'Aktive Buchungen'],
    'Rimuovere questo centro e le sue lezioni seguite?': ['Remove this club and its tracked classes?', '¿Quitar este centro y sus clases seguidas?', 'Retirer ce club et ses cours suivis ?', 'Dieses Studio und seine verfolgten Kurse entfernen?'],
    'Scrivi l\'URL del centro (quello del widget mywellness).': ['Type the club URL (the one of the mywellness widget).', 'Escribe la URL del centro (la del widget mywellness).', 'Saisissez l\'URL du club (celle du widget mywellness).', 'Gib die Studio-URL ein (die des mywellness-Widgets).'],
    'Verifica del centro e login…': ['Checking the club and logging in…', 'Comprobando el centro e iniciando sesión…', 'Vérification du club et connexion…', 'Studio wird geprüft, Anmeldung…'],
    'Stai modificando': ['You are editing', 'Estás modificando', 'Vous modifiez', 'Du bearbeitest'],
    'Le mie impostazioni': ['My settings', 'Mis ajustes', 'Mes réglages', 'Meine Einstellungen'],
    'Le impostazioni predefinite (per chi non ha le sue)': ['The default settings (for users without their own)', 'Los ajustes predeterminados (para quien no tiene los suyos)', 'Les réglages par défaut (pour ceux qui n\'ont pas les leurs)', 'Die Standardeinstellungen (für Benutzer ohne eigene)'],
    'Queste sono le tue impostazioni personali: valgono per le tue lezioni.': ['These are your personal settings: they apply to your classes.', 'Estos son tus ajustes personales: valen para tus clases.', 'Ce sont vos réglages personnels : ils s\'appliquent à vos cours.', 'Das sind deine persönlichen Einstellungen: sie gelten für deine Kurse.'],
    'Torna alle predefinite': ['Back to defaults', 'Volver a los predeterminados', 'Revenir aux valeurs par défaut', 'Zurück zu den Standardwerten'],
    'Stai usando le impostazioni predefinite: salvando diventano le tue impostazioni personali.': ['You are using the default settings: saving makes them your personal settings.', 'Estás usando los ajustes predeterminados: al guardar se convierten en tus ajustes personales.', 'Vous utilisez les réglages par défaut : en enregistrant, ils deviennent vos réglages personnels.', 'Du nutzt die Standardeinstellungen: beim Speichern werden sie zu deinen persönlichen Einstellungen.'],
    'Valgono per tutti gli utenti che non hanno impostazioni personali.': ['They apply to every user without personal settings.', 'Valen para todos los usuarios sin ajustes personales.', 'Ils s\'appliquent à tous les utilisateurs sans réglages personnels.', 'Sie gelten für alle Benutzer ohne persönliche Einstellungen.'],
    'Tornare alle impostazioni predefinite?': ['Back to the default settings?', '¿Volver a los ajustes predeterminados?', 'Revenir aux réglages par défaut ?', 'Zurück zu den Standardeinstellungen?'],
    'Disdette su mywellness:': ['Cancelled on mywellness:', 'Canceladas en mywellness:', 'Annulées sur mywellness :', 'Auf mywellness storniert:'],
    "Uscite dalla lista d'attesa:": ['Left the waiting list:', 'Salidas de la lista de espera:', 'Sorties de la liste d\'attente :', 'Warteliste verlassen:'],
    'Non riuscito:': ['Failed:', 'No conseguido:', 'Échec :', 'Fehlgeschlagen:'],
    "Rimuovere la lezione? Se è prenotata viene disdetta anche su mywellness; se è in lista d'attesa ne esce.": ['Remove the class? If booked it is cancelled on mywellness too; if on the waiting list it leaves it.', '¿Quitar la clase? Si está reservada se cancela también en mywellness; si está en lista de espera, sale de ella.', 'Retirer le cours ? S\'il est réservé, il est aussi annulé sur mywellness ; s\'il est en liste d\'attente, il la quitte.', 'Kurs entfernen? Wenn gebucht, wird er auch auf mywellness storniert; auf der Warteliste wird sie verlassen.'],
    "Fermare la ricorrenza? Tutte le lezioni future di questa serie vengono rimosse e, se prenotate o in lista d'attesa, disdette su mywellness.": ['Stop the recurrence? All future classes of this series are removed and, if booked or on the waiting list, cancelled on mywellness.', '¿Detener la recurrencia? Todas las clases futuras de esta serie se quitan y, si están reservadas o en lista de espera, se cancelan en mywellness.', 'Arrêter la récurrence ? Tous les cours futurs de cette série sont retirés et, s\'ils sont réservés ou en liste d\'attente, annulés sur mywellness.', 'Wiederholung beenden? Alle künftigen Kurse dieser Serie werden entfernt und, falls gebucht oder auf der Warteliste, auf mywellness storniert.'],
    'Nome e cognome': ['Full name', 'Nombre y apellidos', 'Nom et prénom', 'Vor- und Nachname'], 'Nickname': ['Nickname', 'Apodo', 'Pseudo', 'Spitzname'], 'Email': ['Email', 'Correo', 'E-mail', 'E-Mail'],
    'Genere': ['Gender', 'Género', 'Genre', 'Geschlecht'], 'Uomo': ['Man', 'Hombre', 'Homme', 'Mann'], 'Donna': ['Woman', 'Mujer', 'Femme', 'Frau'],
    'Data di nascita': ['Date of birth', 'Fecha de nacimiento', 'Date de naissance', 'Geburtsdatum'], 'anni': ['years', 'años', 'ans', 'Jahre'],
    'Unità di misura': ['Units', 'Unidades', 'Unités', 'Einheiten'], 'Metrico': ['Metric', 'Métrico', 'Métrique', 'Metrisch'], 'Imperiale': ['Imperial', 'Imperial', 'Impérial', 'Imperial'],
    'Iscritto dal': ['Member since', 'Miembro desde', 'Membre depuis', 'Mitglied seit'], 'Fuso orario': ['Time zone', 'Zona horaria', 'Fuseau horaire', 'Zeitzone'],
    'Dati tecnici': ['Technical data', 'Datos técnicos', 'Données techniques', 'Technische Daten'], 'ID utente': ['User ID', 'ID de usuario', 'ID utilisateur', 'Benutzer-ID'],
    'Persone': ['People', 'Personas', 'Personnes', 'Personen'],
    'Compagni di corso': ['Classmates', 'Compañeros de clase', 'Camarades de cours', 'Kurskollegen'],
    'Ingrandisci': ['Enlarge', 'Ampliar', 'Agrandir', 'Vergrößern'], 'Cerca nome o nickname': ['Search name or nickname', 'Buscar nombre o apodo', 'Rechercher un nom ou un pseudo', 'Name oder Spitzname suchen'], 'Chi partecipa': ['Who is in', 'Quién participa', 'Qui participe', 'Wer dabei ist'],
    "Il gateway legge gli iscritti delle lezioni che segui o hai prenotato (ogni poche ore, e poco prima dell'inizio). Sono gli stessi dati pubblici che mostra l'app Technogym: nickname, foto, nome e cognome del profilo pubblico; chi ha il profilo privato resta anonimo (e se lo rende privato il nome viene cancellato). Tutto resta nel database del gateway (people.db).": ['The gateway reads the participants of the classes you track or booked (every few hours and shortly before the start). These are the same public data the Technogym app shows: nickname, picture, first and last name of the public profile; private profiles stay anonymous (and the name is erased when a profile turns private). Everything stays in the gateway database (people.db).', 'El gateway lee los inscritos de las clases que sigues o has reservado (cada pocas horas y poco antes del inicio). Son los mismos datos públicos que muestra la app Technogym: apodo, foto, nombre y apellidos del perfil público; los perfiles privados permanecen anónimos (y el nombre se borra si el perfil pasa a privado). Todo queda en la base de datos del gateway (people.db).', 'La passerelle lit les inscrits des cours que vous suivez ou avez réservés (toutes les quelques heures et peu avant le début). Ce sont les mêmes données publiques que montre l\'app Technogym : pseudo, photo, nom et prénom du profil public ; les profils privés restent anonymes (et le nom est effacé si le profil devient privé). Tout reste dans la base de la passerelle (people.db).', 'Das Gateway liest die Teilnehmer der Kurse, die du verfolgst oder gebucht hast (alle paar Stunden und kurz vor Beginn). Es sind dieselben öffentlichen Daten wie in der Technogym-App: Spitzname, Foto, Vor- und Nachname des öffentlichen Profils; private Profile bleiben anonym (und der Name wird gelöscht, wenn ein Profil privat wird). Alles bleibt in der Datenbank des Gateways (people.db).'],
    'Lettura degli iscritti da mywellness…': ['Reading participants from mywellness…', 'Leyendo inscritos de mywellness…', 'Lecture des inscrits depuis mywellness…', 'Teilnehmer werden von mywellness gelesen…'],
    'iscritti': ['participants', 'inscritos', 'inscrits', 'Teilnehmer'], 'aggiornato': ['updated', 'actualizado', 'mis à jour', 'aktualisiert'], 'Nessun iscritto visibile.': ['No visible participants.', 'Ningún inscrito visible.', 'Aucun inscrit visible.', 'Keine sichtbaren Teilnehmer.'],
    'Caricamento…': ['Loading…', 'Cargando…', 'Chargement…', 'Wird geladen…'], 'Profilo privato': ['Private profile', 'Perfil privado', 'Profil privé', 'Privates Profil'],
    'visto': ['seen', 'visto', 'vu', 'gesehen'], 'nuovo': ['new', 'nuevo', 'nouveau', 'neu'], 'lezioni insieme a te o seguite dal gateway': ['classes with you or tracked by the gateway', 'clases contigo o seguidas por el gateway', 'cours avec vous ou suivis par la passerelle', 'Kurse mit dir oder vom Gateway verfolgt'],
    'iscritto': ['joined', 'inscrito', 'inscrit', 'angemeldet'], 'postazione': ['station', 'puesto', 'poste', 'Platz'], 'settimana': ['week', 'semana', 'semaine', 'Woche'],
    'dal': ['since', 'desde', 'depuis', 'seit'], 'ultima volta': ['last time', 'última vez', 'dernière fois', 'zuletzt'], 'Lezioni frequentate': ['Classes attended', 'Clases frecuentadas', 'Cours suivis', 'Besuchte Kurse'],
    'Presenze registrate': ['Recorded attendance', 'Asistencias registradas', 'Présences enregistrées', 'Erfasste Teilnahmen'],
    'Nessun socio ancora registrato: apri una lezione in Lezioni → 👥 oppure aspetta la prossima lettura automatica.': ['No members recorded yet: open a class in Classes → 👥 or wait for the next automatic read.', 'Aún no hay socios registrados: abre una clase en Clases → 👥 o espera la próxima lectura automática.', 'Aucun membre enregistré pour l\'instant : ouvrez un cours dans Cours → 👥 ou attendez la prochaine lecture automatique.', 'Noch keine Mitglieder erfasst: öffne einen Kurs unter Kurse → 👥 oder warte auf die nächste automatische Lesung.'],
    'soci': ['members', 'socios', 'membres', 'Mitglieder'], 'lezioni': ['classes', 'clases', 'cours', 'Kurse'], 'presenze': ['attendances', 'asistencias', 'présences', 'Teilnahmen'],
    'Invia riepilogo su Telegram': ['Send summary to Telegram', 'Enviar resumen a Telegram', 'Envoyer le résumé sur Telegram', 'Zusammenfassung an Telegram senden'], 'Inviato.': ['Sent.', 'Enviado.', 'Envoyé.', 'Gesendet.'],
    'Anche alle': ['Also at', 'También a las', 'Aussi à', 'Auch um'], 'Secondo orario di primo tentativo nello stesso giorno (vuoto = nessuno)': ['Second first-attempt time on the same day (empty = none)', 'Segunda hora de primer intento el mismo día (vacío = ninguna)', 'Deuxième heure de première tentative le même jour (vide = aucune)', 'Zweite Uhrzeit für den ersten Versuch am selben Tag (leer = keine)'],
    'e alle': ['and at', 'y a las', 'et à', 'und um'], 'Nuovo tentativo alle': ['Next attempt at', 'Nuevo intento a las', 'Nouvelle tentative à', 'Neuer Versuch um'], 'conclusa': ['ended', 'terminada', 'terminé', 'beendet'], 'Indietro': ['Back', 'Atrás', 'Retour', 'Zurück'],
    'Iscritto alle prossime lezioni': ['Booked into upcoming classes', 'Inscrito en las próximas clases', 'Inscrit aux prochains cours', 'Für kommende Kurse angemeldet'], 'Lezioni passate': ['Past classes', 'Clases pasadas', 'Cours passés', 'Vergangene Kurse'],
    'Valida dal': ['Valid from', 'Válida desde', 'Valable dès', 'Gültig ab'], 'Max a settimana': ['Max per week', 'Máx. por semana', 'Max par semaine', 'Max. pro Woche'],
    'Osservazione vicino alla lezione: ogni (s)': ['Watching close to the class: every (s)', 'Observación cerca de la clase: cada (s)', 'Observation proche du cours : toutes les (s)', 'Beobachtung kurz vor dem Kurs: alle (s)'],
    'Vicino alla lezione = ultime (ore)': ['Close to the class = last (hours)', 'Cerca de la clase = últimas (horas)', 'Proche du cours = dernières (heures)', 'Kurz vor dem Kurs = letzte (Stunden)'], 'Giorni di calendario': ['Calendar days', 'Días de calendario', 'Jours de calendrier', 'Kalendertage'],
    'Notifiche prioritarie (Time Sensitive)': ['Time Sensitive notifications', 'Notificaciones prioritarias (Time Sensitive)', 'Notifications prioritaires (Time Sensitive)', 'Zeitkritische Mitteilungen (Time Sensitive)'],
    'Salva': ['Save', 'Guardar', 'Enregistrer', 'Sichern'], 'Impostazioni salvate.': ['Settings saved.', 'Ajustes guardados.', 'Réglages enregistrés.', 'Einstellungen gesichert.'],
    "Solo l'amministratore può modificare le impostazioni.": ['Only the administrator can change the settings.', 'Solo el administrador puede cambiar los ajustes.', 'Seul l\'administrateur peut modifier les réglages.', 'Nur der Administrator kann die Einstellungen ändern.'],
    'Stato': ['Status', 'Estado', 'État', 'Status'], 'Versione': ['Version', 'Versión', 'Version', 'Version'], 'Avviato': ['Started', 'Iniciado', 'Démarré', 'Gestartet'],
    'Push APNs': ['APNs push', 'Push APNs', 'Push APNs', 'APNs-Push'], 'attivo': ['active', 'activo', 'actif', 'aktiv'], 'non configurato': ['not configured', 'no configurado', 'non configuré', 'nicht konfiguriert'],
    'Indirizzo pubblico': ['Public address', 'Dirección pública', 'Adresse publique', 'Öffentliche Adresse'],
    'Invia notifica di prova ai miei dispositivi': ['Send a test notification to my devices', 'Enviar notificación de prueba a mis dispositivos', 'Envoyer une notification test à mes appareils', 'Testmitteilung an meine Geräte senden'],
    'APNs non configurato': ['APNs not configured', 'APNs no configurado', 'APNs non configuré', 'APNs nicht konfiguriert'],
    // registro
    'Registro attività': ['Activity log', 'Registro de actividad', 'Journal d\'activité', 'Aktivitätsprotokoll'], 'Tutti i profili': ['All profiles', 'Todos los perfiles', 'Tous les profils', 'Alle Profile'],
    'Tutti i livelli': ['All levels', 'Todos los niveles', 'Tous les niveaux', 'Alle Stufen'], 'Successi': ['Successes', 'Éxitos', 'Succès', 'Erfolge'], 'Avvisi': ['Warnings', 'Avisos', 'Avertissements', 'Warnungen'], 'Errori': ['Errors', 'Errores', 'Erreurs', 'Fehler'],
    'Nessuna attività.': ['No activity.', 'Sin actividad.', 'Aucune activité.', 'Keine Aktivität.'],
    'Si aggiorna da solo ogni 20 secondi': ['Refreshes on its own every 20 seconds', 'Se actualiza solo cada 20 segundos', 'S\'actualise seul toutes les 20 secondes', 'Aktualisiert sich alle 20 Sekunden selbst'],
    'Account mywellness': ['mywellness account', 'Cuenta mywellness', 'Compte mywellness', 'mywellness-Konto'],
    'Collega account mywellness': ['Link mywellness account', 'Vincular cuenta mywellness', 'Lier un compte mywellness', 'mywellness-Konto verknüpfen'],
    'Collega': ['Link', 'Vincular', 'Lier', 'Verknüpfen'], 'Annulla': ['Cancel', 'Cancelar', 'Annuler', 'Abbrechen'], 'Modifica': ['Edit', 'Editar', 'Modifier', 'Bearbeiten'],
    'Password gateway attuale (per cambiarla)': ['Current gateway password (to change it)', 'Contraseña actual del gateway (para cambiarla)', 'Mot de passe actuel du gateway (pour le changer)', 'Aktuelles Gateway-Passwort (zum Ändern)'],
    'Inserisci anche la password gateway attuale.': ['Enter your current gateway password too.', 'Introduce también la contraseña actual del gateway.', 'Saisissez aussi le mot de passe actuel du gateway.', 'Gib auch das aktuelle Gateway-Passwort ein.'],
    'Password gateway aggiornata.': ['Gateway password updated.', 'Contraseña del gateway actualizada.', 'Mot de passe du gateway mis à jour.', 'Gateway-Passwort aktualisiert.'],
    'Nuova password gateway (vuoto = invariata)': ['New gateway password (empty = unchanged)', 'Nueva contraseña del gateway (vacío = sin cambios)', 'Nouveau mot de passe du gateway (vide = inchangé)', 'Neues Gateway-Passwort (leer = unverändert)'],
    'Non hai ancora collegato il tuo account mywellness: usa "Aggiungi profilo" con "È il mio account mywellness" (oppure "Collega account mywellness" nella tabella utenti).': ['You have not linked your mywellness account yet: use "Add profile" with "It is my mywellness account" (or "Link mywellness account" in the users table).', 'Aún no has vinculado tu cuenta mywellness: usa "Añadir perfil" con "Es mi cuenta mywellness" (o "Vincular cuenta mywellness" en la tabla de usuarios).', 'Vous n\'avez pas encore lié votre compte mywellness : utilisez « Ajouter un profil » avec « C\'est mon compte mywellness » (ou « Lier un compte mywellness » dans la table des utilisateurs).', 'Du hast dein mywellness-Konto noch nicht verknüpft: nutze „Profil hinzufügen“ mit „Es ist mein mywellness-Konto“ (oder „mywellness-Konto verknüpfen“ in der Benutzertabelle).'],
    'Utenti e account mywellness': ['Users and mywellness accounts', 'Usuarios y cuentas mywellness', 'Utilisateurs et comptes mywellness', 'Benutzer und mywellness-Konten'],
    "Ogni utente del gateway è una persona con il suo account Technogym mywellness: entra nell'app con nome utente e password del gateway, mentre il gateway usa l'account mywellness per prenotare. I profili \"famiglia\" sono visibili a tutti; ognuno vede di default il proprio.": ['Each gateway user is a person with their own Technogym mywellness account: they sign in to the app with the gateway username and password, while the gateway uses the mywellness account to book. "Family" profiles are visible to everyone; each person sees their own by default.', 'Cada usuario del gateway es una persona con su cuenta Technogym mywellness: entra en la app con usuario y contraseña del gateway, mientras el gateway usa la cuenta mywellness para reservar. Los perfiles "familia" son visibles para todos; cada uno ve el suyo por defecto.', 'Chaque utilisateur du gateway est une personne avec son compte Technogym mywellness : il se connecte à l\'app avec l\'identifiant et le mot de passe du gateway, tandis que le gateway réserve avec le compte mywellness. Les profils « famille » sont visibles par tous ; chacun voit le sien par défaut.', 'Jeder Gateway-Benutzer ist eine Person mit eigenem Technogym-mywellness-Konto: er meldet sich in der App mit Gateway-Benutzername und -Passwort an, während das Gateway mit dem mywellness-Konto bucht. „Familien“-Profile sehen alle; jeder sieht standardmäßig sein eigenes.'],
    'Nome utente (per entrare)': ['Username (to sign in)', 'Nombre de usuario (para entrar)', 'Nom d\'utilisateur (pour se connecter)', 'Benutzername (zum Anmelden)'],
    'Password gateway (almeno 6 caratteri)': ['Gateway password (at least 6 characters)', 'Contraseña del gateway (mínimo 6 caracteres)', 'Mot de passe du gateway (au moins 6 caractères)', 'Gateway-Passwort (mindestens 6 Zeichen)'],
    'Visibilità del profilo': ['Profile visibility', 'Visibilidad del perfil', 'Visibilité du profil', 'Sichtbarkeit des Profils'],
    'Solo questa persona': ['Only this person', 'Solo esta persona', 'Cette personne seulement', 'Nur diese Person'],
    'Solo il proprietario': ['Owner only', 'Solo el propietario', 'Propriétaire seulement', 'Nur Besitzer'],
    'Appartiene a': ['Belongs to', 'Pertenece a', 'Appartient à', 'Gehört zu'], '— nessun utente —': ['— no user —', '— ningún usuario —', '— aucun utilisateur —', '— kein Benutzer —'],
    'senza utente': ['no user', 'sin usuario', 'sans utilisateur', 'ohne Benutzer'],
    'Nuova password mywellness (vuoto = invariata)': ['New mywellness password (empty = unchanged)', 'Nueva contraseña mywellness (vacío = sin cambios)', 'Nouveau mot de passe mywellness (vide = inchangé)', 'Neues mywellness-Passwort (leer = unverändert)'],
    'Nessun account mywellness: aggiungi un utente qui sopra.': ['No mywellness account: add a user above.', 'Ninguna cuenta mywellness: añade un usuario arriba.', 'Aucun compte mywellness : ajoutez un utilisateur ci-dessus.', 'Kein mywellness-Konto: füge oben einen Benutzer hinzu.'],
    'Email e password mywellness sono obbligatorie: ogni utente è una persona con il suo account mywellness.': ['mywellness email and password are required: each user is a person with their own mywellness account.', 'El correo y la contraseña de mywellness son obligatorios: cada usuario es una persona con su cuenta mywellness.', 'E-mail et mot de passe mywellness sont obligatoires : chaque utilisateur est une personne avec son compte mywellness.', 'mywellness-E-Mail und -Passwort sind Pflicht: jeder Benutzer ist eine Person mit eigenem mywellness-Konto.'],
    'Utente creato, ma profilo mywellness non aggiunto:': ['User created, but the mywellness profile was not added:', 'Usuario creado, pero el perfil mywellness no se añadió:', 'Utilisateur créé, mais le profil mywellness n\'a pas été ajouté :', 'Benutzer erstellt, aber mywellness-Profil nicht hinzugefügt:'],
    'Utente e profilo mywellness creati.': ['User and mywellness profile created.', 'Usuario y perfil mywellness creados.', 'Utilisateur et profil mywellness créés.', 'Benutzer und mywellness-Profil erstellt.'],
    "Esci dalla lista d'attesa": ['Leave the waiting list', 'Salir de la lista de espera', 'Quitter la liste d\'attente', 'Warteliste verlassen'],
    "Uscire dalla lista d'attesa su mywellness? La lezione non verrà più seguita.": ['Leave the waiting list on mywellness? The class will no longer be tracked.', '¿Salir de la lista de espera en mywellness? La clase dejará de seguirse.', 'Quitter la liste d\'attente sur mywellness ? Le cours ne sera plus suivi.', 'Warteliste auf mywellness verlassen? Der Kurs wird nicht mehr verfolgt.'],
    "Uscita dalla lista d'attesa.": ['Left the waiting list.', 'Has salido de la lista de espera.', 'Liste d\'attente quittée.', 'Warteliste verlassen.'],
    '+ Nuovo utente': ['+ New user', '+ Nuevo usuario', '+ Nouvel utilisateur', '+ Neuer Benutzer'], 'Nuovo utente': ['New user', 'Nuevo usuario', 'Nouvel utilisateur', 'Neuer Benutzer'],
    'Tocca un utente per modificare tutti i suoi parametri.': ['Click a user to edit all their settings.', 'Toca un usuario para modificar todos sus parámetros.', 'Cliquez sur un utilisateur pour modifier tous ses paramètres.', 'Klicke auf einen Benutzer, um alle Einstellungen zu bearbeiten.'],
    'Account mywellness senza utente': ['mywellness accounts without a user', 'Cuentas mywellness sin usuario', 'Comptes mywellness sans utilisateur', 'mywellness-Konten ohne Benutzer'],
    "Account rimasti senza persona (per esempio dopo l'eliminazione di un utente): assegnali a un utente dalla sua finestra, oppure rimuovili.": ['Accounts left without a person (for example after deleting a user): assign them to a user from their dialog, or remove them.', 'Cuentas sin persona (por ejemplo tras eliminar un usuario): asígnalas a un usuario desde su ventana, o elimínalas.', 'Comptes sans personne (par exemple après la suppression d\'un utilisateur) : attribuez-les à un utilisateur depuis sa fenêtre, ou supprimez-les.', 'Konten ohne Person (z. B. nach dem Löschen eines Benutzers): weise sie einem Benutzer in dessen Fenster zu oder entferne sie.'],
    'Nessuno.': ['None.', 'Ninguna.', 'Aucun.', 'Keine.'], 'nessuno': ['none', 'ninguna', 'aucun', 'keines'],
    'Login mywellness': ['mywellness login', 'Login mywellness', 'Connexion mywellness', 'mywellness-Login'],
    'Accesso al gateway': ['Gateway access', 'Acceso al gateway', 'Accès au gateway', 'Gateway-Zugang'],
    'Obbligatorio: ogni utente è una persona con il suo account mywellness.': ['Required: each user is a person with their own mywellness account.', 'Obligatorio: cada usuario es una persona con su cuenta mywellness.', 'Obligatoire : chaque utilisateur est une personne avec son compte mywellness.', 'Pflicht: jeder Benutzer ist eine Person mit eigenem mywellness-Konto.'],
    'Nessun account collegato.': ['No account linked.', 'Ninguna cuenta vinculada.', 'Aucun compte lié.', 'Kein Konto verknüpft.'],
    'Assegna un account esistente': ['Assign an existing account', 'Asignar una cuenta existente', 'Attribuer un compte existant', 'Vorhandenes Konto zuweisen'],
    '— nuovo account qui sotto —': ['— new account below —', '— nueva cuenta abajo —', '— nouveau compte ci-dessous —', '— neues Konto unten —'],
    'Rifai login mywellness': ['Log in to mywellness again', 'Repetir login mywellness', 'Se reconnecter à mywellness', 'Erneut bei mywellness anmelden'],
    'Scollega account': ['Unlink account', 'Desvincular cuenta', 'Dissocier le compte', 'Konto trennen'], 'Rimuovi account': ['Remove account', 'Eliminar cuenta', 'Supprimer le compte', 'Konto entfernen'],
    'Crea utente': ['Create user', 'Crear usuario', 'Créer l\'utilisateur', 'Benutzer erstellen'], 'Chiudi': ['Close', 'Cerrar', 'Fermer', 'Schließen'], 'Elimina utente': ['Delete user', 'Eliminar usuario', 'Supprimer l\'utilisateur', 'Benutzer löschen'],
    'Salvataggio…': ['Saving…', 'Guardando…', 'Enregistrement…', 'Speichern…'], 'Login mywellness riuscito.': ['mywellness login succeeded.', 'Login mywellness correcto.', 'Connexion mywellness réussie.', 'mywellness-Login erfolgreich.'],
    "Per cambiare la tua password usa l'app o chiedi a un amministratore.": ['To change your password use the app or ask an administrator.', 'Para cambiar tu contraseña usa la app o pide a un administrador.', 'Pour changer votre mot de passe, utilisez l\'app ou demandez à un administrateur.', 'Zum Ändern deines Passworts nutze die App oder frage einen Administrator.'],
    'Obbligatorio per gli utenti normali (senza account non vedrebbero nulla); facoltativo per un amministratore solo locale, che vede e gestisce tutti i profili.': ['Required for regular users (without an account they would see nothing); optional for a local-only administrator, who sees and manages every profile.', 'Obligatorio para los usuarios normales (sin cuenta no verían nada); opcional para un administrador solo local, que ve y gestiona todos los perfiles.', 'Obligatoire pour les utilisateurs normaux (sans compte ils ne verraient rien) ; facultatif pour un administrateur local, qui voit et gère tous les profils.', 'Pflicht für normale Benutzer (ohne Konto sähen sie nichts); optional für einen rein lokalen Administrator, der alle Profile sieht und verwaltet.'],
    'Un utente normale deve avere il suo account mywellness (altrimenti non vedrebbe nulla). Per un account solo locale scegli il ruolo Amministratore.': ['A regular user must have their own mywellness account (otherwise they would see nothing). For a local-only account choose the Administrator role.', 'Un usuario normal debe tener su cuenta mywellness (si no, no vería nada). Para una cuenta solo local elige el rol Administrador.', 'Un utilisateur normal doit avoir son compte mywellness (sinon il ne verrait rien). Pour un compte local, choisissez le rôle Administrateur.', 'Ein normaler Benutzer braucht sein mywellness-Konto (sonst sähe er nichts). Für ein rein lokales Konto wähle die Rolle Administrator.'],
    "Ogni utente entra con nome utente e password del gateway in casa e con la VPN, con Pocket ID da internet. Un utente normale ha il suo account Technogym mywellness e vede solo quello; un amministratore vede e gestisce tutti i profili e può anche essere solo locale, senza account mywellness. Tocca un utente per modificare tutti i suoi parametri.": ['Each user signs in with the gateway username and password at home and over the VPN, with Pocket ID from the internet. A regular user has their own Technogym mywellness account and sees only that; an administrator sees and manages every profile and may be local-only, without a mywellness account. Click a user to edit all their settings.', 'Cada usuario entra con usuario y contraseña del gateway en casa y con la VPN, con Pocket ID desde internet. Un usuario normal tiene su cuenta Technogym mywellness y ve solo esa; un administrador ve y gestiona todos los perfiles y puede ser solo local, sin cuenta mywellness. Toca un usuario para modificar todos sus parámetros.', 'Chaque utilisateur se connecte avec l\'identifiant et le mot de passe du gateway à la maison et via le VPN, avec Pocket ID depuis internet. Un utilisateur normal a son compte Technogym mywellness et ne voit que celui-ci ; un administrateur voit et gère tous les profils et peut être local uniquement, sans compte mywellness. Cliquez sur un utilisateur pour modifier tous ses paramètres.', 'Jeder Benutzer meldet sich zu Hause und per VPN mit Gateway-Benutzername und -Passwort an, aus dem Internet mit Pocket ID. Ein normaler Benutzer hat sein Technogym-mywellness-Konto und sieht nur dieses; ein Administrator sieht und verwaltet alle Profile und kann rein lokal ohne mywellness-Konto sein. Klicke auf einen Benutzer, um alle Einstellungen zu bearbeiten.'],
    "Una regola con un nome (es. Reformer) vince sempre, anche con \"Segui l'orario del centro\" attivo; quell'opzione riguarda solo le lezioni coperte da *, per cui si usa l'apertura comunicata da mywellness.": ['A named rule (e.g. Reformer) always wins, even with "Follow the club\'s opening time" on; that option only concerns classes covered by *, for which the opening time reported by mywellness is used.', 'Una regla con nombre (p. ej. Reformer) siempre gana, incluso con "Seguir la hora de apertura del centro" activado; esa opción solo afecta a las clases cubiertas por *, para las que se usa la apertura indicada por mywellness.', 'Une règle nommée (ex. Reformer) l\'emporte toujours, même avec « Suivre l\'heure d\'ouverture du club » activé ; cette option ne concerne que les cours couverts par *, pour lesquels l\'ouverture indiquée par mywellness est utilisée.', 'Eine benannte Regel (z. B. Reformer) gewinnt immer, auch bei aktivem „Der Öffnungszeit des Studios folgen“; diese Option betrifft nur Kurse unter *, für die die von mywellness gemeldete Öffnung gilt.'],
    'Max prenotazioni': ['Max bookings', 'Máx. reservas', 'Réservations max', 'Max. Buchungen'], 'limite del profilo': ['profile limit', 'límite del perfil', 'limite du profil', 'Profil-Limit'],
    '0 = solo il limite del profilo': ['0 = profile limit only', '0 = solo el límite del perfil', '0 = seulement la limite du profil', '0 = nur das Profil-Limit'],
    'Ritmo normale; nelle 4 ore prima della lezione il gateway controlla il doppio più spesso': ['Normal pace; in the 4 hours before the class the gateway checks twice as often', 'Ritmo normal; en las 4 horas previas a la clase el gateway comprueba el doble de frecuente', 'Rythme normal ; dans les 4 heures avant le cours le gateway vérifie deux fois plus souvent', 'Normaler Takt; in den 4 Stunden vor dem Kurs prüft das Gateway doppelt so oft'],
    'Nessun profilo': ['No profiles', 'Ningún perfil', 'Aucun profil', 'Keine Profile'],
    'Rimuovere il profilo e le sue lezioni seguite?': ['Remove the profile and its tracked classes?', '¿Eliminar el perfil y sus clases seguidas?', 'Supprimer le profil et ses cours suivis ?', 'Profil und seine verfolgten Kurse entfernen?'],
    'Eliminare utente?': ['Delete user?', '¿Eliminar usuario?', 'Supprimer l\'utilisateur ?', 'Benutzer löschen?'],
  };
  // frasi con numeri/date: regex → template
  const P = [
    [/^Prenotazioni attive (\d+)\/(\d+)(.*) · motore attivo, prossimo controllo (.+)$/, ['Active bookings $1/$2$3 · engine running, next check $4', 'Reservas activas $1/$2$3 · motor activo, próxima comprobación $4', 'Réservations actives $1/$2$3 · moteur actif, prochaine vérification $4', 'Aktive Buchungen $1/$2$3 · Motor aktiv, nächste Prüfung $4']],
    [/^(\d+) liberi su (\d+)$/, ['$1 free of $2', '$1 libres de $2', '$1 libres sur $2', '$1 frei von $2']],
    [/^Apre (.+)$/, ['Opens $1', 'Abre $1', 'Ouvre $1', 'Öffnet $1']],
    [/^Prenoto (.+)$/, ['Booking $1', 'Reservaré $1', 'Je réserve $1', 'Buche $1']],
    [/^Ultimo controllo (.+) · tentativi (\d+)$/, ['Last check $1 · attempts $2', 'Última comprobación $1 · intentos $2', 'Dernière vérification $1 · tentatives $2', 'Letzte Prüfung $1 · Versuche $2']],
    [/^(\d+) in corso su (\d+)$/, ['$1 in progress of $2', '$1 en curso de $2', '$1 en cours sur $2', '$1 laufend von $2']],
    [/^profilo di (.+)$/, ['profile of $1', 'perfil de $1', 'profil de $1', 'Profil von $1']],
    [/^ok (.+)$/, ['ok $1', 'ok $1', 'ok $1', 'ok $1']],
    [/^inviata a (\d+) dispositivi$/, ['sent to $1 devices', 'enviada a $1 dispositivos', 'envoyée à $1 appareils', 'an $1 Geräte gesendet']],
  ];
  const LANGS = ['en', 'es', 'fr', 'de'];
  let lang = 'it';
  try { lang = localStorage.getItem('wg.lang') || (navigator.language || 'it').slice(0, 2); } catch (e) {}
  if (!['it', ...LANGS].includes(lang)) lang = 'en';

  function tr(text) {
    if (lang === 'it') return text;
    const i = LANGS.indexOf(lang);
    const key = text.trim();
    if (!key) return text;
    if (T[key]) return text.replace(key, T[key][i]);
    for (const [re, out] of P) { const m = key.match(re); if (m) return text.replace(key, key.replace(re, out[i])); }
    return text;
  }
  const SKIP = new Set(['SCRIPT', 'STYLE', 'CODE']);
  function walk(node) {
    if (node.nodeType === 3) { const v = tr(node.nodeValue); if (v !== node.nodeValue) node.nodeValue = v; return; }
    if (node.nodeType !== 1 || SKIP.has(node.tagName)) return;
    for (const a of ['placeholder', 'title']) if (node.hasAttribute && node.hasAttribute(a)) { const v = tr(node.getAttribute(a)); if (v !== node.getAttribute(a)) node.setAttribute(a, v); }
    if (node.tagName === 'INPUT' && node.type === 'button') { const v = tr(node.value); if (v !== node.value) node.value = v; }
    node.childNodes.forEach(walk);
  }
  function apply(root) { if (lang !== 'it') walk(root || document.body); document.documentElement.lang = lang; }
  window.i18n = { get lang() { return lang; }, apply, t: tr };
  T['Mostra password'] = ['Show password', 'Mostrar contraseña', 'Afficher le mot de passe', 'Passwort anzeigen'];
  T['Nascondi password'] = ['Hide password', 'Ocultar contraseña', 'Masquer le mot de passe', 'Passwort verbergen'];
  T['Aspetto e lingua'] = ['Appearance and language', 'Aspecto e idioma', 'Apparence et langue', 'Darstellung und Sprache'];
  T['Motore e regole di prenotazione'] = ['Engine and booking rules', 'Motor y reglas de reserva', 'Moteur et règles de réservation', 'Engine und Buchungsregeln'];
  // livello di sicurezza (0.2.14)
  Object.assign(T, {
    'Livello di sicurezza': ['Security level', 'Nivel de seguridad', 'Niveau de sécurité', 'Sicherheitsniveau'],
    'Calcolo in corso…': ['Calculating…', 'Calculando…', 'Calcul en cours…', 'Wird berechnet…'],
    'Gateway, container e app iPhone': ['Gateway, container and iPhone app', 'Gateway, contenedor y app de iPhone', 'Gateway, conteneur et app iPhone', 'Gateway, Container und iPhone-App'],
    "Un punteggio da 0 a 100 calcolato ogni volta da controlli sullo stato vero: utenti e accessi, prove sul codice del gateway, intestazioni delle risposte, permessi dei file con password e token, container (utente, base, privilegi, memoria), dispositivi collegati. Ogni controllo pesa da 1 a 3: a posto vale tutto, «attenzione» metà, «rischio» niente. Livello alto da 90, medio da 65; un rischio grave porta sempre a basso. Tocca una riga per il dettaglio e cosa fare.": [
      'A score from 0 to 100, recalculated each time from checks on the real state: users and sign-in, tests on the gateway code, response headers, permissions of the files holding passwords and tokens, container (user, base image, privileges, memory), connected devices. Each check weighs 1 to 3: OK counts fully, "warning" half, "risk" nothing. High from 90, medium from 65; a serious risk always means low. Tap a row for details and what to do.',
      'Una puntuación de 0 a 100 calculada cada vez con comprobaciones sobre el estado real: usuarios y accesos, pruebas del código del gateway, cabeceras de las respuestas, permisos de los archivos con contraseñas y tokens, contenedor (usuario, imagen base, privilegios, memoria), dispositivos conectados. Cada comprobación pesa de 1 a 3: correcto vale todo, «atención» la mitad, «riesgo» nada. Alto desde 90, medio desde 65; un riesgo grave siempre da bajo. Toca una fila para ver el detalle y qué hacer.',
      'Un score de 0 à 100 recalculé à chaque fois à partir de contrôles sur l\'état réel : utilisateurs et accès, tests du code du gateway, en-têtes des réponses, permissions des fichiers contenant mots de passe et jetons, conteneur (utilisateur, image de base, privilèges, mémoire), appareils connectés. Chaque contrôle pèse de 1 à 3 : correct compte entièrement, « attention » à moitié, « risque » rien. Élevé dès 90, moyen dès 65 ; un risque grave donne toujours faible. Touchez une ligne pour le détail et quoi faire.',
      'Ein Wert von 0 bis 100, jedes Mal aus Prüfungen des echten Zustands berechnet: Benutzer und Anmeldung, Tests des Gateway-Codes, Antwort-Header, Rechte der Dateien mit Passwörtern und Tokens, Container (Benutzer, Basis-Image, Rechte, Speicher), verbundene Geräte. Jede Prüfung wiegt 1 bis 3: in Ordnung zählt voll, „Achtung“ halb, „Risiko“ nichts. Hoch ab 90, mittel ab 65; ein schweres Risiko ergibt immer niedrig. Tippe auf eine Zeile für Details und Abhilfe.'],
    'Alto': ['High', 'Alto', 'Élevé', 'Hoch'], 'Medio': ['Medium', 'Medio', 'Moyen', 'Mittel'], 'Basso': ['Low', 'Bajo', 'Faible', 'Niedrig'],
    'a posto': ['OK', 'correctos', 'corrects', 'in Ordnung'], 'da migliorare': ['to improve', 'a mejorar', 'à améliorer', 'zu verbessern'], 'a rischio': ['at risk', 'en riesgo', 'à risque', 'mit Risiko'],
    'ok': ['OK', 'correcto', 'correct', 'in Ordnung'], 'attenzione': ['warning', 'atención', 'attention', 'Achtung'], 'rischio': ['risk', 'riesgo', 'risque', 'Risiko'],
    'App iPhone': ['iPhone app', 'App de iPhone', 'App iPhone', 'iPhone-App'],
    'in arrivo': ['coming', 'en camino', 'à venir', 'kommt'], 'Cosa fare:': ['What to do:', 'Qué hacer:', 'Quoi faire :', 'Abhilfe:'],
    'Calcolato': ['Calculated', 'Calculado', 'Calculé', 'Berechnet'], 'versione': ['version', 'versión', 'version', 'Version'], 'Ricalcola': ['Recalculate', 'Recalcular', 'Recalculer', 'Neu berechnen'],
    'Configurazione iniziale chiusa': ['Initial setup closed', 'Configuración inicial cerrada', 'Configuration initiale fermée', 'Ersteinrichtung geschlossen'],
    'Blocco dei tentativi di accesso': ['Sign-in attempt lockout', 'Bloqueo de intentos de acceso', 'Blocage des tentatives de connexion', 'Sperre bei Anmeldeversuchen'],
    'Header di sicurezza e CSP': ['Security headers and CSP', 'Cabeceras de seguridad y CSP', 'En-têtes de sécurité et CSP', 'Sicherheits-Header und CSP'],
    'Sessioni della web UI': ['Web UI sessions', 'Sesiones de la interfaz web', 'Sessions de l\'interface web', 'Sitzungen der Web-Oberfläche'],
    'Timeout delle connessioni': ['Connection timeouts', 'Tiempos de espera de las conexiones', 'Délais des connexions', 'Verbindungs-Timeouts'],
    'Soci visibili solo ai centri dei propri profili': ['Members visible only for your own profiles\' clubs', 'Socios visibles solo para los centros de tus perfiles', 'Membres visibles uniquement pour les clubs de vos profils', 'Mitglieder nur für die Studios der eigenen Profile sichtbar'],
    'Token del bot Telegram fuori da log e risposte': ['Telegram bot token kept out of logs and responses', 'Token del bot de Telegram fuera de registros y respuestas', 'Jeton du bot Telegram absent des journaux et réponses', 'Telegram-Bot-Token nicht in Protokollen und Antworten'],
    'Chiave di cifratura delle password mywellness': ['Encryption key for mywellness passwords', 'Clave de cifrado de las contraseñas mywellness', 'Clé de chiffrement des mots de passe mywellness', 'Schlüssel für die mywellness-Passwörter'],
    'Token dei dispositivi salvati come impronta': ['Device tokens stored as hashes', 'Tokens de los dispositivos guardados como hash', 'Jetons des appareils stockés sous forme d\'empreinte', 'Geräte-Tokens als Hash gespeichert'],
    'Sessioni mywellness cifrate': ['Encrypted mywellness sessions', 'Sesiones mywellness cifradas', 'Sessions mywellness chiffrées', 'Verschlüsselte mywellness-Sitzungen'],
    'Permessi dei file in /config': ['Permissions of the files in /config', 'Permisos de los archivos en /config', 'Permissions des fichiers dans /config', 'Rechte der Dateien in /config'],
    'Gira senza privilegi di root': ['Runs without root privileges', 'Funciona sin privilegios de root', 'Tourne sans privilèges root', 'Läuft ohne Root-Rechte'],
    'Immagine base supportata': ['Supported base image', 'Imagen base con soporte', 'Image de base prise en charge', 'Unterstütztes Basis-Image'],
    'Niente nuovi privilegi (no-new-privileges)': ['No new privileges (no-new-privileges)', 'Sin nuevos privilegios (no-new-privileges)', 'Pas de nouveaux privilèges (no-new-privileges)', 'Keine neuen Rechte (no-new-privileges)'],
    'Solo le capability necessarie': ['Only the capabilities it needs', 'Solo las capabilities necesarias', 'Seulement les capabilities nécessaires', 'Nur die nötigen Capabilities'],
    'Limite di memoria': ['Memory limit', 'Límite de memoria', 'Limite de mémoire', 'Speicherlimit'],
    'Dispositivi collegati in uso': ['Connected devices in use', 'Dispositivos conectados en uso', 'Appareils connectés utilisés', 'Verbundene Geräte in Gebrauch'],
    'App aggiornata': ['App up to date', 'App actualizada', 'App à jour', 'App aktuell'],
    'Password mywellness legate al proprio profilo': ['mywellness passwords bound to their profile', 'Contraseñas mywellness ligadas a su perfil', 'Mots de passe mywellness liés à leur profil', 'mywellness-Passwörter an ihr Profil gebunden'],
    'Chiave delle notifiche push protetta': ['Push notification key protected', 'Clave de las notificaciones push protegida', 'Clé des notifications push protégée', 'Push-Schlüssel geschützt'],
  });
  // chiusure del centro (0.2.16)
  Object.assign(T, {
    'Chiusure del centro': ['Club closures', 'Cierres del centro', 'Fermetures du club', 'Schließtage des Studios'],
    'Caricamento…': ['Loading…', 'Cargando…', 'Chargement…', 'Wird geladen…'],
    'Centro chiuso': ['Club closed', 'Centro cerrado', 'Club fermé', 'Studio geschlossen'],
    'Nei giorni di chiusura il gateway non prova a prenotare: le lezioni seguite restano ferme come «Centro chiuso» e ripartono da sole se la chiusura viene tolta. Le festività nazionali italiane sono chiuse in automatico; se il centro quel giorno apre, segnala aperta.': [
      'On closure days the gateway does not try to book: tracked classes stay on hold as “Club closed” and resume by themselves if the closure is removed. Italian national holidays are closed automatically; if the club opens that day, mark it open.',
      'En los días de cierre el gateway no intenta reservar: las clases seguidas quedan en pausa como «Centro cerrado» y se reanudan solas si se quita el cierre. Los festivos nacionales italianos se cierran automáticamente; si el centro abre ese día, márcalo abierto.',
      'Les jours de fermeture, le gateway n\'essaie pas de réserver : les cours suivis restent en pause comme « Club fermé » et reprennent seuls si la fermeture est retirée. Les jours fériés nationaux italiens sont fermés automatiquement ; si le club ouvre ce jour-là, marquez-le ouvert.',
      'An Schließtagen versucht das Gateway nicht zu buchen: verfolgte Kurse bleiben als „Studio geschlossen“ angehalten und laufen von selbst weiter, wenn der Schließtag entfernt wird. Italienische Nationalfeiertage sind automatisch geschlossen; öffnet das Studio an dem Tag, markiere ihn als offen.'],
    'Quando': ['When', 'Cuándo', 'Quand', 'Wann'], 'Motivo': ['Reason', 'Motivo', 'Motif', 'Grund'], 'Origine': ['Source', 'Origen', 'Origine', 'Quelle'],
    'Lezioni ferme': ['Classes on hold', 'Clases en pausa', 'Cours en pause', 'Angehaltene Kurse'],
    'inserita a mano': ['added by hand', 'añadido a mano', 'ajoutée à la main', 'manuell eingetragen'],
    'festività nazionale': ['national holiday', 'festivo nacional', 'jour férié national', 'Nationalfeiertag'],
    'avviso del centro': ['club notice', 'aviso del centro', 'avis du club', 'Hinweis des Studios'],
    'Segna aperto': ['Mark open', 'Marcar abierto', 'Marquer ouvert', 'Als offen markieren'],
    'Altre festività nazionali': ['Other national holidays', 'Otros festivos nacionales', 'Autres jours fériés nationaux', 'Weitere Nationalfeiertage'],
    'Richiudi': ['Close again', 'Volver a cerrar', 'Refermer', 'Wieder schließen'],
    'Nessuna chiusura in programma.': ['No closures scheduled.', 'Ningún cierre previsto.', 'Aucune fermeture prévue.', 'Keine Schließtage geplant.'],
    'Festività in cui il centro è aperto:': ['Holidays when the club is open:', 'Festivos en los que el centro abre:', 'Jours fériés où le club est ouvert :', 'Feiertage, an denen das Studio offen ist:'],
    'Aggiungi chiusura': ['Add closure', 'Añadir cierre', 'Ajouter une fermeture', 'Schließtag hinzufügen'],
    'Dal': ['From', 'Desde', 'Du', 'Von'], 'Al (vuoto = un giorno)': ['To (empty = one day)', 'Hasta (vacío = un día)', 'Au (vide = un jour)', 'Bis (leer = ein Tag)'],
    'Dalle (vuoto = tutto il giorno)': ['From time (empty = all day)', 'Desde las (vacío = todo el día)', 'De (vide = toute la journée)', 'Ab Uhrzeit (leer = ganzer Tag)'],
    'Alle': ['To time', 'Hasta las', 'À', 'Bis Uhrzeit'],
    'es. Club chiuso per manutenzione': ['e.g. Club closed for maintenance', 'p. ej. Club cerrado por mantenimiento', 'ex. Club fermé pour maintenance', 'z. B. Studio wegen Wartung geschlossen'],
    "Le chiusure le cambia l'amministratore.": ['Closures are changed by the administrator.', 'Los cierres los cambia el administrador.', 'Les fermetures sont modifiées par l\'administrateur.', 'Schließtage ändert der Administrator.'],
    'Segnare il centro aperto in questa festività? Il gateway tornerà a prenotare quel giorno.': ['Mark the club open on this holiday? The gateway will book on that day again.', '¿Marcar el centro abierto en este festivo? El gateway volverá a reservar ese día.', 'Marquer le club ouvert ce jour férié ? Le gateway réservera de nouveau ce jour-là.', 'Studio an diesem Feiertag als offen markieren? Das Gateway bucht an dem Tag wieder.'],
    'Togliere questa chiusura? Le lezioni ferme tornano in prenotazione.': ['Remove this closure? Classes on hold go back to booking.', '¿Quitar este cierre? Las clases en pausa vuelven a reservarse.', 'Retirer cette fermeture ? Les cours en pause reprennent la réservation.', 'Diesen Schließtag entfernen? Angehaltene Kurse werden wieder gebucht.'],
  });
  // vacanze e abbonamenti sospesi (0.2.26)
  Object.assign(T, {
    'Vacanze e sospensioni': ['Holidays and suspensions', 'Vacaciones y suspensiones', 'Vacances et suspensions', 'Urlaub und Pausen'],
    'In vacanza': ['On holiday', 'De vacaciones', 'En vacances', 'Im Urlaub'],
    'Abbonamento sospeso': ['Membership paused', 'Abono suspendido', 'Abonnement suspendu', 'Mitgliedschaft pausiert'],
    'abbonamento sospeso': ['membership paused', 'abono suspendido', 'abonnement suspendu', 'Mitgliedschaft pausiert'],
    'vacanza': ['holiday', 'vacaciones', 'vacances', 'Urlaub'],
    'in programma': ['scheduled', 'previstos', 'prévus', 'geplant'],
    'giorno': ['day', 'día', 'jour', 'Tag'], 'giorni': ['days', 'días', 'jours', 'Tage'],
    "Quando sei in vacanza o hai sospeso l'abbonamento il gateway non prenota le lezioni di quei profili: restano ferme e ripartono da sole quando il periodo finisce o lo togli. Le lezioni già prenotate restano: disdicile qui se non ci vai.": [
      'While you are on holiday or your membership is paused the gateway does not book classes for those profiles: they stay on hold and resume by themselves when the period ends or you remove it. Classes already booked stay: cancel them here if you will not go.',
      'Mientras estás de vacaciones o con el abono suspendido el gateway no reserva clases para esos perfiles: quedan en pausa y se reanudan solas cuando termina el periodo o lo quitas. Las clases ya reservadas se mantienen: anúlalas aquí si no vas a ir.',
      'Pendant tes vacances ou si ton abonnement est suspendu, le gateway ne réserve pas de cours pour ces profils : ils restent en pause et reprennent seuls à la fin de la période ou quand tu la retires. Les cours déjà réservés restent : annule-les ici si tu n\'y vas pas.',
      'Während du im Urlaub bist oder die Mitgliedschaft pausiert, bucht das Gateway für diese Profile keine Kurse: Sie bleiben angehalten und laufen von selbst weiter, wenn der Zeitraum endet oder du ihn entfernst. Bereits gebuchte Kurse bleiben: Storniere sie hier, wenn du nicht hingehst.'],
    'Nessun periodo in programma.': ['No periods scheduled.', 'Ningún periodo previsto.', 'Aucune période prévue.', 'Keine Zeiträume geplant.'],
    'Aggiungi periodo': ['Add period', 'Añadir periodo', 'Ajouter une période', 'Zeitraum hinzufügen'],
    'Modifica periodo': ['Edit period', 'Editar periodo', 'Modifier la période', 'Zeitraum bearbeiten'],
    'Salva modifiche': ['Save changes', 'Guardar cambios', 'Enregistrer', 'Änderungen speichern'],
    'Tipo': ['Type', 'Tipo', 'Type', 'Art'], 'Nota': ['Note', 'Nota', 'Note', 'Notiz'], 'Per chi': ['For whom', 'Para quién', 'Pour qui', 'Für wen'],
    'es. Vacanze di Natale': ['e.g. Christmas holidays', 'p. ej. Vacaciones de Navidad', 'ex. Vacances de Noël', 'z. B. Weihnachtsurlaub'],
    'Già prenotate in questo periodo: il gateway non le disdice da solo.': ['Already booked in this period: the gateway does not cancel them by itself.', 'Ya reservadas en este periodo: el gateway no las anula solo.', 'Déjà réservés pendant cette période : le gateway ne les annule pas tout seul.', 'In diesem Zeitraum schon gebucht: Das Gateway storniert sie nicht von selbst.'],
    'Togliere questo periodo? Le lezioni ferme tornano in prenotazione.': ['Remove this period? Classes on hold go back to booking.', '¿Quitar este periodo? Las clases en pausa vuelven a reservarse.', 'Retirer cette période ? Les cours en pause reviennent en réservation.', 'Diesen Zeitraum entfernen? Angehaltene Kurse werden wieder gebucht.'],
    'Disdire questa lezione su mywellness?': ['Cancel this class on mywellness?', '¿Anular esta clase en mywellness?', 'Annuler ce cours sur mywellness ?', 'Diesen Kurs bei mywellness stornieren?'],
    'Scegli almeno un profilo.': ['Choose at least one profile.', 'Elige al menos un perfil.', 'Choisis au moins un profil.', 'Wähle mindestens ein Profil.'],
    'Attenzione: in questo periodo ci sono lezioni già prenotate. Il gateway non le disdice da solo: trovi il pulsante Disdici sotto il periodo.': ['Note: there are classes already booked in this period. The gateway does not cancel them by itself: you will find the Cancel button under the period.', 'Atención: en este periodo hay clases ya reservadas. El gateway no las anula solo: encontrarás el botón Anular bajo el periodo.', 'Attention : il y a des cours déjà réservés pendant cette période. Le gateway ne les annule pas tout seul : le bouton Annuler est sous la période.', 'Achtung: In diesem Zeitraum sind schon Kurse gebucht. Das Gateway storniert sie nicht von selbst: Den Button Stornieren findest du unter dem Zeitraum.'],
  });
  T['Valgono per questo browser.'] = ['They apply to this browser.', 'Valen para este navegador.', 'Ils s\'appliquent à ce navigateur.', 'Gelten für diesen Browser.'];
  // aspetto dell'app (build 28): stesse traduzioni dell'app Wellness Booking
  Object.assign(T, {
    'Prenota': ['Book', 'Reservar', 'Réserver', 'Buchen'],
    'Colore app': ['App color', 'Color de la app', 'Couleur de l\'app', 'App-Farbe'],
    'Verde acqua (originale)': ['Teal (original)', 'Verde agua (original)', 'Bleu sarcelle (original)', 'Türkis (Original)'],
    'Blu': ['Blue', 'Azul', 'Bleu', 'Blau'], 'Verde': ['Green', 'Verde', 'Vert', 'Grün'], 'Arancione': ['Orange', 'Naranja', 'Orange', 'Orange'],
    'Viola': ['Purple', 'Violeta', 'Violet', 'Lila'], 'Rosso': ['Red', 'Rojo', 'Rouge', 'Rot'], 'Grafite': ['Graphite', 'Grafito', 'Graphite', 'Graphit'],
    'Nero': ['Black', 'Negro', 'Noir', 'Schwarz'],
    'tutto il giorno': ['all day', 'todo el día', 'toute la journée', 'ganztägig'],
    'lezione ferma': ['class paused', 'clase en pausa', 'cours en pause', 'Kurs pausiert'],
    'lezioni ferme': ['classes paused', 'clases en pausa', 'cours en pause', 'Kurse pausiert'],
  });

  function bindPrefs() {
    const th = document.getElementById('theme'), lg = document.getElementById('lang');
    if (!th || !lg) return;
    try { th.value = localStorage.getItem('wg.theme') || 'system'; } catch (e) {}
    lg.value = lang;
    th.onchange = () => { try { localStorage.setItem('wg.theme', th.value); } catch (e) {} if (th.value === 'system') delete document.documentElement.dataset.theme; else document.documentElement.dataset.theme = th.value; };
    lg.onchange = () => { try { localStorage.setItem('wg.lang', lg.value); } catch (e) {} location.reload(); };
  }
  /* occhio per mostrare/nascondere le password */
  function addEyes(root) {
    (root.querySelectorAll ? root.querySelectorAll('input[type=password]:not([data-eye])') : []).forEach(inp => {
      inp.dataset.eye = '1';
      const wrap = document.createElement('div'); wrap.className = 'pw';
      inp.parentNode.insertBefore(wrap, inp); wrap.appendChild(inp);
      const EYE = '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z"/><circle cx="12" cy="12" r="3"/></svg>';
      const EYE_OFF = '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24"/><line x1="1" y1="1" x2="23" y2="23"/></svg>';
      const b = document.createElement('button'); b.type = 'button'; b.className = 'eye'; b.title = tr('Mostra password'); b.innerHTML = EYE; b.setAttribute('aria-label', tr('Mostra password'));
      b.onclick = () => { const show = inp.type === 'password'; inp.type = show ? 'text' : 'password'; b.innerHTML = show ? EYE_OFF : EYE; b.title = tr(show ? 'Nascondi password' : 'Mostra password'); };
      wrap.appendChild(b);
    });
  }
  // Pocket ID (0.2.25)
  Object.assign(T, {
    'Da internet si entra con Pocket ID (passkey).': ['From the internet you sign in with Pocket ID (passkey).', 'Desde internet se entra con Pocket ID (passkey).', 'Depuis internet, on se connecte avec Pocket ID (passkey).', 'Aus dem Internet meldest du dich mit Pocket ID (Passkey) an.'],
    'Accedi con Pocket ID': ['Sign in with Pocket ID', 'Entrar con Pocket ID', 'Se connecter avec Pocket ID', 'Mit Pocket ID anmelden'],
    "Utente e password valgono solo in casa o con la VPN. La prima volta collega Pocket ID da Impostazioni › Pocket ID, entrando in casa o dall'app già collegata.": ['Username and password only work at home or over the VPN. The first time, link Pocket ID under Settings › Pocket ID, signing in at home or from the already connected app.', 'Usuario y contraseña solo valen en casa o con la VPN. La primera vez vincula Pocket ID en Ajustes › Pocket ID, entrando en casa o desde la app ya conectada.', 'Identifiant et mot de passe ne valent qu\'à la maison ou via le VPN. La première fois, liez Pocket ID dans Réglages › Pocket ID, en vous connectant à la maison ou depuis l\'app déjà connectée.', 'Benutzername und Passwort gelten nur zu Hause oder per VPN. Verknüpfe Pocket ID beim ersten Mal unter Einstellungen › Pocket ID, zu Hause angemeldet oder aus der bereits verbundenen App.'],
    'Collegato': ['Linked', 'Vinculado', 'Lié', 'Verknüpft'], 'Non collegato': ['Not linked', 'No vinculado', 'Non lié', 'Nicht verknüpft'], 'da fare': ['to do', 'pendiente', 'à faire', 'offen'],
    'Da internet entri con Pocket ID (passkey); in casa e con la VPN anche con utente e password.': ['From the internet you sign in with Pocket ID (passkey); at home and over the VPN also with username and password.', 'Desde internet entras con Pocket ID (passkey); en casa y con la VPN también con usuario y contraseña.', 'Depuis internet vous entrez avec Pocket ID (passkey) ; à la maison et via le VPN aussi avec identifiant et mot de passe.', 'Aus dem Internet mit Pocket ID (Passkey); zu Hause und per VPN auch mit Benutzername und Passwort.'],
    'Collega un altro account': ['Link another account', 'Vincular otra cuenta', 'Lier un autre compte', 'Anderes Konto verknüpfen'],
    'Scollega Pocket ID': ['Unlink Pocket ID', 'Desvincular Pocket ID', 'Délier Pocket ID', 'Pocket ID trennen'],
    'Collega Pocket ID': ['Link Pocket ID', 'Vincular Pocket ID', 'Lier Pocket ID', 'Pocket ID verknüpfen'],
    'Da internet si entra solo con Pocket ID: collegalo una volta qui. Ti chiederà la passkey e poi tornerai su questa pagina.': ['From the internet you can only sign in with Pocket ID: link it here once. It will ask for your passkey and bring you back to this page.', 'Desde internet solo se entra con Pocket ID: vincúlalo aquí una vez. Te pedirá la passkey y volverás a esta página.', 'Depuis internet, on n\'entre qu\'avec Pocket ID : liez-le ici une fois. Il demandera votre passkey puis vous ramènera sur cette page.', 'Aus dem Internet geht es nur mit Pocket ID: verknüpfe es hier einmal. Es fragt nach deinem Passkey und bringt dich zurück auf diese Seite.'],
    "Per Pocket ID serve l'indirizzo https del gateway.": ['Pocket ID needs the gateway\'s https address.', 'Pocket ID necesita la dirección https del gateway.', 'Pocket ID nécessite l\'adresse https du gateway.', 'Pocket ID braucht die https-Adresse des Gateways.'],
    'Sessione scaduta: entra di nuovo.': ['Session expired: please sign in again.', 'Sesión caducada: vuelve a entrar.', 'Session expirée : reconnectez-vous.', 'Sitzung abgelaufen: bitte erneut anmelden.'],
    'Pocket ID collegato: da internet ora entri con Pocket ID.': ['Pocket ID linked: from the internet you now sign in with Pocket ID.', 'Pocket ID vinculado: desde internet ahora entras con Pocket ID.', 'Pocket ID lié : depuis internet vous entrez désormais avec Pocket ID.', 'Pocket ID verknüpft: aus dem Internet meldest du dich jetzt mit Pocket ID an.'],
    'Scollegare Pocket ID? Da internet non potrai più entrare finché non lo ricolleghi (in casa resta la password).': ['Unlink Pocket ID? You will not be able to sign in from the internet until you link it again (the password still works at home).', '¿Desvincular Pocket ID? Desde internet no podrás entrar hasta que lo vuelvas a vincular (en casa sigue la contraseña).', 'Délier Pocket ID ? Vous ne pourrez plus entrer depuis internet tant que vous ne l\'aurez pas relié (le mot de passe reste valable à la maison).', 'Pocket ID trennen? Aus dem Internet kannst du dich erst wieder anmelden, wenn du es neu verknüpfst (zu Hause bleibt das Passwort).'],
  });
  window.i18n = Object.assign(window.i18n || {}, { bindPrefs, addEyes });

  document.addEventListener('DOMContentLoaded', () => {
    bindPrefs(); addEyes(document.body);
    apply(document.body);
    new MutationObserver(muts => { for (const m of muts) m.addedNodes.forEach(n => { if (n.nodeType === 1) addEyes(n); }); })
      .observe(document.body, { childList: true, subtree: true });
    new MutationObserver(muts => { if (lang === 'it') return; for (const m of muts) { m.addedNodes.forEach(walk); if (m.type === 'characterData') walk(m.target); } })
      .observe(document.body, { childList: true, subtree: true, characterData: true });
  });
})();
