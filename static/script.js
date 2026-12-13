const API = "https://api.binance.com/api/v3";
const $ = id => document.getElementById(id);
const q = s => document.querySelector(s);
const NOMS = { BTC: "Bitcoin", ETH: "Ethereum", SOL: "Solana", ADA: "Cardano",
    DOGE: "Dogecoin", TRX: "TRON", DOT: "Polkadot", LTC: "Litecoin", LINK: "Chainlink",
    AVAX: "Avalanche", BCH: "Bitcoin Cash", UNI: "Uniswap", XLM: "Stellar" };

let cryptos = [], choix = "BTCEUR", filtre = "tout";
let favoris = JSON.parse(localStorage.getItem("cryptonix-favoris") || "[]");

const code = c => c.symbol.replace("EUR", "");
const nom = c => NOMS[code(c)] || code(c);
const euro = (v, options = { maximumFractionDigits: 8 }) =>
    Number(v).toLocaleString("fr-FR", { style: "currency", currency: "EUR", ...options });
const volume = v => euro(v, { notation: "compact", maximumFractionDigits: 2 });
const pourcent = v => (v >= 0 ? "+" : "") + v.toFixed(2) + "%";
const couleur = v => v < 0 ? "red" : "green";
const json = async url => {
    const r = await fetch(API + url);
    if (!r.ok) throw new Error("Erreur API : " + r.status);
    return r.json();
};

/* Données */
async function charger() {
    try {
        cryptos = (await json("/ticker/24hr"))
            .filter(c => c.symbol.endsWith("EUR") && Number(c.lastPrice) > 0)
            .map(c => ({ symbol: c.symbol, prix: Number(c.lastPrice),
                volume: Number(c.quoteVolume), variation: Number(c.priceChangePercent) }))
            .sort((a, b) => b.volume - a.volume);
        const heure = new Date().toLocaleTimeString("fr-FR");
        $("etat-chargement").textContent = "Données réelles Binance • " + heure;
        $("last-update").textContent = "Dernière mise à jour : " + heure;
        $("coin-grid").innerHTML = cryptos.slice(0, 4).map(c => `
            <article class="coin">
                <div class="coin-header">
                    <div><h3>${nom(c)}</h3><p>${code(c)} / EUR</p></div><span>●</span>
                </div>
                <h2>${euro(c.prix)}</h2>
                <p>Volume : ${volume(c.volume)}
                   <b class="${couleur(c.variation)}">${pourcent(c.variation)}</b></p>
            </article>`).join("");
        tableau();
        infos();
        await graphique();
    } catch (erreur) {
        console.error(erreur);
        $("etat-chargement").textContent = "Erreur de connexion.";
    }
}

function tableau() {
    const texte = $("recherche-crypto").value.trim().toLowerCase();
    $("market-body").innerHTML = cryptos
        .filter(c => (code(c) + " " + nom(c)).toLowerCase().includes(texte))
        .filter(c => filtre === "tout" || (filtre === "hausse" ? c.variation > 0 : c.variation < 0))
        .slice(0, 50)
        .map(c => `
            <tr data-marche="${c.symbol}">
                <td><button class="bouton-favori">${favoris.includes(c.symbol) ? "★" : "☆"}</button>
                    ${nom(c)} (${code(c)})</td>
                <td>Cryptomonnaie</td>
                <td>${euro(c.prix)}</td>
                <td>${volume(c.volume)}</td>
                <td class="${couleur(c.variation)}">${pourcent(c.variation)}</td>
            </tr>`).join("");
}

async function graphique() {
    const c = cryptos.find(x => x.symbol === choix);
    if (!c) return;
    $("chart-name").textContent = `${nom(c)} (${code(c)})`;
    $("chart-price").textContent = euro(c.prix);
    $("chart-change").textContent = pourcent(c.variation);
    $("chart-change").className = couleur(c.variation);

    const jours = (await json(`/klines?symbol=${choix}&interval=1d&limit=30`))
        .map(b => b.slice(1, 5).map(Number));
    const max = Math.max(...jours.map(j => j[1]));
    const ecart = max - Math.min(...jours.map(j => j[2])) || 1;
    const pct = v => v / ecart * 100;
    const barre = (classe, haut, taille, gauche, largeur = "") =>
        `<i class="${classe}" style="position:absolute;top:${pct(max - haut)}%;
         height:${Math.max(pct(taille), 1)}%;left:${gauche};${largeur}"></i>`;

    $("chart-prices").innerHTML = [0, 1, 2, 3, 4]
        .map(i => `<span>${euro(max - ecart * i / 4)}</span>`).join("");
    $("candles").innerHTML = jours.map(([ouv, haut, bas, fin]) => {
        const sens = fin >= ouv ? "up" : "down";
        return `<div class="bougie" style="position:relative;height:100%;flex:1">
            ${barre(sens, haut, haut - bas, "45%")}
            ${barre(sens, Math.max(ouv, fin), Math.abs(fin - ouv), "25%", "width:50%")}
        </div>`;
    }).join("");
}

function infos() {
    $("transactions").innerHTML = `
        <p class="muted">Les données de marché sont actualisées automatiquement.</p>
        <p><strong>Source :</strong> Binance</p>
        <p><strong>Devise :</strong> Euro (€)</p>
        <p><strong>Favoris :</strong> ${favoris.length}</p>`;
    $("profits").textContent = favoris.length;
}

/* Recherche, filtres et favoris */
$("recherche-crypto").addEventListener("input", tableau);
["tout", "hausse", "baisse"].forEach(f =>
    $("filtre-" + f).onclick = () => { filtre = f; tableau(); });

$("market-body").onclick = e => {
    const marche = e.target.closest("tr")?.dataset.marche;
    if (!marche) return;
    if (!e.target.closest(".bouton-favori")) {
        choix = marche;
        return graphique();
    }
    favoris = favoris.includes(marche)
        ? favoris.filter(f => f !== marche) : [...favoris, marche];
    localStorage.setItem("cryptonix-favoris", JSON.stringify(favoris));
    tableau();
    infos();
};

/* Menu */
const liens = document.querySelectorAll(".sidebar nav a");
const accueil = q(".main .content");
const vue = document.createElement("section");
vue.className = "content";
accueil.after(vue);

const liste = l => l.map(c =>
    `<p>${nom(c)} : ${euro(c.prix)} (${pourcent(c.variation)})</p>`).join("")
    || "<p>Rien à afficher.</p>";

const pages = {
    "Portfolio": () => liste(cryptos.filter(c => favoris.includes(c.symbol))),
    "Actif": () => liste(cryptos.slice(0, 20)),
    "Wallet": () => "<p>Aucun portefeuille connecté.</p>",
    "Transaction": () => "<p>Aucune transaction enregistrée.</p>",
    "Data API": () => "<p>Source : API publique Binance, actualisée toutes les 30 secondes.</p>",
    "Staking Calculator": () => `
        <p>Montant (€) <input id="montant" type="number" value="1000"></p>
        <p>Taux annuel (%) <input id="taux" type="number" value="5"></p>
        <p>Durée (mois) <input id="duree" type="number" value="12"></p>
        <h2 id="gain"></h2>`,
    "Mon compte": () => `
        <p>Nom : <input id="pseudo" placeholder="Ton prénom"></p>
        <p>Favoris : ${favoris.length}</p>`
};

function ouvrir(page) {
    const contenu = pages[page];
    q(".topbar h1").textContent = page;
    liens.forEach(l => l.classList.toggle("active", l.textContent.includes(page)));
    accueil.style.display = contenu ? "none" : "";
    vue.style.display = contenu ? "" : "none";
    vue.innerHTML = contenu ? `<div class="panel">${contenu()}</div>` : "";
    if ($("pseudo")) $("pseudo").value = localStorage.getItem("cryptonix-pseudo") || "";
    calculer();
}

function calculer() {
    if (!$("gain")) return;
    const gain = $("montant").value * $("taux").value / 100 * $("duree").value / 12;
    $("gain").textContent = "Gain estimé : " + euro(gain);
}

vue.oninput = () => {
    if ($("pseudo")) localStorage.setItem("cryptonix-pseudo", $("pseudo").value);
    calculer();
};

liens.forEach(lien => lien.onclick = e => {
    e.preventDefault();
    ouvrir(lien.textContent.slice(2).trim());
});

/* Boutons du haut : loupe, pique, compte */
const [loupe, pique, compte] = document.querySelectorAll(".profile button");
loupe.onclick = () => { ouvrir("Dashboard"); $("recherche-crypto").focus(); };
pique.onclick = () => ouvrir("Data API");
compte.onclick = () => ouvrir("Mon compte");
$("recherche-crypto").onkeydown = e => {
    if (e.key === "Enter") q(".market").scrollIntoView({ behavior: "smooth" });
};

ouvrir("Dashboard");
charger();
setInterval(charger, 30000);