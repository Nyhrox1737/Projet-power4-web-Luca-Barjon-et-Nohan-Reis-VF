# Puissance 4 Web

Petit projet de Puissance 4 codé en Go. C'est un jeu web simple pour jouer à deux (Rouge vs Jaune).

## Comment lancer le jeu

1. Assurez-vous d'avoir Go installé.
2. Lancez la commande :
   
   go run main.go
   
3. Ouvrez votre navigateur sur [http://localhost:8000](http://localhost:8000).

## Fonctionnalités

- Jeu à 2 joueurs en local.
- Les scores sont sauvegardés automatiquement.
- Interface simple et colorée.

## Comment c'est fait

Le projet est construit autour d'un serveur web en **Go** qui gère toute la logique de la partie.

### Côté Serveur (Go)
- Utilise le package standard net/http pour créer le serveur web.
- La grille de jeu fait6 lignes par 7 colonnes.
- À chaque coup joué, le serveur vérifie automatiquement s'il y a une victoire (alignement de 4 pions) :
  - Horizontalement
  - Verticalement
  - En diagonale
- Les scores sont persistants : ils sont sauvegardés et lus dans un fichier `scores.json` pour ne pas être perdus si on relance le serveur.

### Côté Client (HTML/CSS)
- Les pages HTML sont générées dynamiquement via le moteur de templates de Go (`html/template`).
- Le design est géré en CSS pur (`style.css`) pour l'aspect visuel (couleurs des jetons, grille, mise en page).
