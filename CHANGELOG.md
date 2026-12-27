# Changelog

Notable changes to the game. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

The [browser version](https://daniel-jeffery.me/DeathrowDemake/) always has the latest changes, including unreleased ones.

## [Unreleased]

### Changed

- Knocking out the whole other team is now a real way to win: punches hurt more and kicks twice as much
- Punches and kicks do only a quarter of their damage to teammates
- A team's strength adds less to its damage, so Demons hit less hard compared with other teams
- The computer's players hit back more often instead of running away, punch you less while you carry the disc, and lunge at you when a Deathrow is nearly charged
- When you charge a shot for more than half a second with an opponent close by, a computer teammate comes to knock them over. The computer's teams do the same for each other
- A Deathrow knocks players down for almost two seconds instead of three, because it is now easier to get one off. It also does about a fifth less damage
- A Deathrow takes a quarter of a second longer to charge, but you move almost twice as fast late in the charge. Other shots still reach full speed after one second
- Demons are easier to beat for new players: they hit back and pick fights less often. Their computer players work together much better instead
- Computer teams are more evenly matched. Good defenders no longer react so much faster than the rest, and Marines trade a point of Teamwork for one of Defence

### Fixed

- Two people whose gamepads both disconnected could end up controlling each other's players. Press J or A on the pause screen to swap the gamepads back
- When started from the command line, the game no longer ignores words it doesn't understand, such as `deathrow.exe marines`. It explains the options instead
- In a very small browser window, the edges of the picture were cut off. The whole picture now shrinks to fit, and the Windows version's window can't be made that small

## [0.3.0] - 2026-12-26

Play against a friend, block and roll, and hit harder with Deathrows.

### Added

- Two players against each other on one computer, with the keyboard and a gamepad or two gamepads; press L, C or Y on the second device in the menu to join
- A pause screen, to continue the match or go back to the menu: press Enter, Escape, Start or Back, or switch to another window
- Block with I, V or B: stand still and hold it to stop punches and lunges from the front, until a kick breaks through. With a direction you roll out of the way instead, even of a Deathrow. The computer's players do both too
- An automatic pause when a gamepad in use disconnects, or is missing when a match begins
- A title screen, which leads to the team selection and the help
- A help screen with the controls and the most important rules; it also opens while a match is paused, with L, C or Y

### Changed

- Chance decides which of two equally fast teams reaches the disc first in round 1; it was always the home team, which gave the away team a small advantage when Demons played Demons
- Charging a shot for more than half a second now slows you to a crawl, so find some space before going for a Deathrow
- Passes and shots now slow down as they fly, and roll to a stop. A light tap no longer crosses the court, and a shot is easier to catch the further it has flown
- The disc drops close to a player hit by a Deathrow instead of bouncing far away. A teammate now covers for a goalkeeper who is down
- The computer's players go hard at anyone who is about to finish charging a Deathrow
- A Deathrow now also takes some health from whoever it hits, teammates included; the stronger the thrower's team, the more it hurts
- Holding a shot too long now makes the disc explode in your hands, which costs you some health as well as stunning you
- A lunge now knocks down any opponent it reaches, not just the one with the disc
- Waiting in front of your own goalkeeper no longer wins most matches: attackers knock a second defender out of the way, and your goalkeeper joins the play while you guard the hoop yourself
- The first opponent selected is now Black Dragons instead of Demons, who are the hardest team to beat; you can still choose them

## [0.2.0] - 2026-12-25

Choose your teams, and face better goalkeepers.

### Added

- A menu to choose both teams and compare their strengths, also in the browser
- A choice between a rematch and the menu after a match

### Changed

- Goalkeepers block and tackle a carrier who runs up to their hoop, so tapping shoot right in front of it no longer wins most matches
- Players still in the match get a little health back between rounds
- The `-home` and `-away` options skip the menu

## [0.1.0] - 2026-12-25

The first release.

### Added

**Match**

- Two teams of four on a scrolling court with a raised hoop at each end
- Four one-minute rounds, each after a three-second countdown; score, health and knockouts carry over
- A win on goals or by knocking out the whole opposing team, and a draw when the score is level
- A new match with Enter or Start once one has ended

**Disc**

- Picking up, catching and intercepting the disc, and passes that find a teammate
- Charged shots: the harder the shot, the harder it is to catch
- Deathrow shots, marked by a pulsing green disc, which knock down the first player they hit and explode
- A stun for holding a charge too long
- Hoops that throw the disc back toward the centre after a goal

**Combat**

- A punch, punch, kick combo on one button, which can also hurt teammates
- Health and knockouts that last for the whole match
- Lunges and kicks that knock the disc from a carrier, while punches don't

**Teams and computer players**

- Sea Cats, Marines, Demons and Black Dragons, with their own speed, strength, defence and teamwork
- Team choice with the `-home` and `-away` options
- Computer-controlled teammates and opponents who mark, pass, shoot, keep goal and fight back

**Controls and platforms**

- Keyboard and gamepad, including the D-pad
- Windows and browser versions

[Unreleased]: https://github.com/d-jeffery/DeathrowDemake/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/d-jeffery/DeathrowDemake/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/d-jeffery/DeathrowDemake/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/d-jeffery/DeathrowDemake/releases/tag/v0.1.0
