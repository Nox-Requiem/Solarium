<p align="center"><img src="docs/screenshots/logo.png" width="180" alt="Solarium's logo: a map of the solar system in points of light, with cloudy blue and purple fire burning round it"></p>

# Solarium

**A solar system on your PC, where every planet opens an app, a game or a website.** Put your favorite
app in the middle as the sun, let the others travel round it, and click one to open it. If it's already
open, its window comes to the front.

Solarium is the fire round the whole [Nox Requiem system of apps](https://nox-requiem.github.io), with
[Sol Light](https://github.com/AuroraDizon/SolLight) as the sun.

> **Public beta.** Solarium works, but it's new. Expect rough edges, and please
> [report what you find](#reporting-problems).

![Sol Light as the sun, with Mercury, Venus, Terra Nova, Mars, Jupitoria, Neptuna, Plutonia Archive and Planet X on their orbits, Luna, Europa and Tempest as moons, Pallas in the asteroid belt, and Solarium's cloudy fire round them all](docs/screenshots/system.jpg)

## A look around

| | |
|---|---|
| ![The Solar Auroras settings, with fourteen colorings](docs/screenshots/auroras.jpg) | ![The same solar system in violet fire](docs/screenshots/violet.jpg) |
| **Solar Auroras:** pick the colors of the fire, | or mix a main, secondary and accent color of your own. |
| ![A second solar system with a blue star and made-up games](docs/screenshots/games.jpg) | ![A choice of planets](docs/screenshots/planets.jpg) |
| **More than one sky.** Make one for work and one for games, and flip between them. | **33 planets, moons and stars,** or your own pictures, in rings of polished metal. |

<sub>The games in these pictures are made up.</sub>

## Download

Get **Solarium.for.Windows.zip** from the [newest release](https://github.com/Nox-Requiem/Solarium/releases/latest).

You need 64-bit Windows 10 or 11 with Microsoft Edge (Windows comes with it) or Google Chrome.

**Windows will warn you** that the app is from an unknown publisher ("Windows protected your PC").
That's because Solarium isn't signed with a paid certificate, not because something is wrong. Press
**More info**, then **Run anyway**. Some antivirus programs are also wary of new programs written in
Go. All the source code is here if you'd like to check it or [build it yourself](BUILDING.md).

## Getting started

1. Unzip the download somewhere it can stay, and double-click `Solarium.exe`.
2. Choose how to start in the welcome note: with the Nox Requiem apps, with placeholders (click one to
   choose the app or website it opens), or with an empty sky.
3. Right-click a planet to change its picture, ring, text and place. The gear in the corner lists them all
   and has **Add an app**.
4. The small logos in the bottom left corner are your solar systems. The **+** makes a new one.

**Solar Auroras:** the cloudy fire round the system comes in fourteen colorings, or choose your own main, secondary and
accent color. They're in the gear.

**Your other PCs:** with [Gravity](https://github.com/AuroraDizon/Gravity) on a computer at home that stays on, your solar systems look the
same on every PC. It's in the gear. Everything is locked before it leaves a PC, so the server can't read it. Programs are looked for on each PC by
their name, and where one isn't found, a click on its planet lets you show it.

**The Nox Requiem apps** (Sol Light, Mercury, Luna, Europa, Pallas, Jupitoria, Neptuna, Tempest, Plutonia Archive, Mars, Venus, Terra Nova and Planet X) have a layout of their own: choose
**Start with the Nox Requiem apps** in the welcome note, or **Nox Requiem layout** in the gear at any time. Those on your PC are found
by themselves, and the others lead to their download page. Your other planets stay. [Pallas](https://github.com/AuroraDizon/Pallas) travels in an
asteroid belt of its own.

**Updates:** Solarium checks this project's releases when you open it and twice a day while it's open,
and tells you when there's a new version. One click installs it. You can turn the check off in the gear.

## Privacy

No accounts, no ads, no tracking. Solarium asks GitHub for new versions, and asks a website you add for
its name and icon. That's all. Your planets, time and writing stay on your PC, in `%AppData%\TerraNova`
(Solarium was called Terra Nova until 1.15.0, and your planets stay where they were).
There's more in [SECURITY.md](SECURITY.md).

## Known problems in the beta

- **Not signed on Windows**, so Windows warns on first start (see [Download](#download)).
- **Windows only** for now, and **English only**.
- **Not tried much yet:** Microsoft Store apps and big games as planets. Tell us how it goes.

## Reporting problems

- **On GitHub:** [open an issue](https://github.com/Nox-Requiem/Solarium/issues). Say which version
  (in the gear, near the bottom) and what you did just before.
- **Chat with us** on [Discord](https://discord.gg/v7X4qz9tAx).
- **Security problems:** please don't post them in public. See [SECURITY.md](SECURITY.md).

## License

MIT, by Nox Requiem. See [LICENSE](LICENSE). Some things in Solarium keep their own licenses, all listed in
[web/licenses.txt](web/licenses.txt): the maps on the [planets](web/img/planets/CREDITS.txt) and the
fonts.
