# Keep Awake

Une seule application **.exe** portable avec interface graphique pour empêcher la mise en veille du PC et de l’écran. Aucun droit administrateur.

## Fonctionnalités

- **Un seul fichier** : `keep-awake.exe` (tout est inclus, déplaçable où vous voulez).
- **Interface** : bouton **Activer** / **Désactiver** pour contrôler la fonction.
- **Barre de notification** : l’app reste en mémoire avec une icône dans la zone de notification.
- **Réduire dans la barre de notification** : en fermant la fenêtre (croix), l’app se cache dans la barre de notification au lieu de se fermer. Clic droit sur l’icône → **Afficher** pour rouvrir, **Quitter** pour quitter.
- **Icône** : même icône pour la fenêtre, la barre des tâches, la barre de notification et le fichier **.exe** (Explorateur Windows).

## Utilisation

1. Lancer `keep-awake.exe`.
2. Cliquer sur **Activer** pour empêcher la veille (PC + écran).
3. Cliquer sur **Désactiver** pour réactiver la veille normale.
4. Fermer la fenêtre pour réduire dans la barre de notification ; l’app continue de tourner (et garde l’état activé/désactivé).
5. Clic droit sur l’icône dans la barre de notification → **Afficher** ou **Quitter**.

## Compilation

**Prérequis :** [Go](https://go.dev/dl/) installé.

```powershell
cd <dossier-du-projet>
go mod tidy
go-winres make
go build -ldflags="-s -w -H=windowsgui" -o keep-awake.exe .
```

Ou double-cliquer sur `build.bat`.

- `-H=windowsgui` : pas de fenêtre console, uniquement l’interface graphique.
- `-ldflags="-s -w"` : exe plus léger.

Le fichier `keep-awake.exe` généré est autonome et portable. L’icône (lune barrée, fond transparent) est dans `icon-moon.png`.
