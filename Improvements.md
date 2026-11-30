> **STATUS: IMPLEMENTED** (all 35 items). Items 1 to 6: `feature/improvements-pass-1`. Items 7 and 8: `feature/space-shift-momentum`. Items 9 to 13: `feature/improvements-pass-3`. Items 14 to 17: `feature/improvements-pass-4`. Items 18 and 19: `feature/improvements-pass-5`. Items 20 to 25: `feature/improvements-pass-6`. Items 26 to 31: `feature/improvements-pass-7`. Items 32 to 35: `feature/improvements-pass-8`.
> Details, assumptions and test notes are in [Improvements_results.md](Improvements_results.md).
> _Watermark: reviewed and implemented by Claude Code (Claude Sonnet 5.5), items 1 to 8 on 2026-11-04, items 9 to 13 on 2026-11-07, items 14 to 17 on 2026-11-08, items 18 and 19 on 2026-11-09, items 20 to 25 on 2026-11-11, items 26 to 31 on 2026-11-14, items 32 to 35 on 2026-11-15._

---

1. Currently we are only entering one wall when we are dodging. That should not be the case. We should be able to enter any wall - Even ceiling and floor based on the direction or key combination (Q/W/E/A/S/D + dodge button).
2. When dodging into the walls, we arestill able to move forward and backward. That should not happen. We are in 2d so we can only move in that surface.
3. Abilities should not be only to be used on player. Dodge can be used on enemies if I hold a modifier button - Shifft for example. In that case, the enemies are sucked into walls and ejected with high speed. Colliding with them deals damage, and gives multiple aura points even.
4. We need to increase the pace of combat - It should be fast enough to create excitement. No need for light based telegraphs and such. Just animate the hand/leg movements, bullets, etc.
5. We need pause button, main menu as well - Start a new game, continue existing game, settings (key bindings), sound, etc.
6. The dodge is always of fixed time - 1 second or 0.5 seconds after which the character automatically pops out of the 2d surface.

Added from follow-up discussion (not in the original list):

7. When dimension shift (skill 1) happens, there are three possibilities: the player goes into 2D, projectiles go into 2D, or enemies go into 2D. Momentum is preserved in all of them. A projectile that enters 2D keeps travelling in that plane (the component of its momentum along the plane) and follows its trajectory again when it ejects. Enemies are the same: if they had prior momentum they keep exerting it. To show this clearly, enemies get acceleration and deceleration. The hero does not need inertia ("he is literally a reality warper"); enemies are the ones that need it, because it lets players create combos.
8. Dodge (dimension shift) moves to **Space**. Dodge + Shift + a direction shifts the space in front of the player in that direction: Q = up, W/A/S/D as the common directions, E = down.

Added in the third pass:

9. CHange the energy costs of all skills to 1.
10. Coin shield can be comboed with momentum shift -> Giving a direction input + momentum shigft copmmand will give momentum in the said direction. Those who hit the shield when it moves take damage, and your aura meter increases.
11. The timestop power must be changed - It should be dimension shift into 4d - When used, the time stops, hero appears in all the places near enemies simultaneously, and blasts them off, and it goes back to normal (Hero again appears in the place he was before initiating the attack).
12. The mob attacks need to have a small windup (0.25 sec or something) so that their attacks are not undodgeable, and can be reacted to.
13. Projectile speeds should increase, but at the sametime we need a telegraph animation.

Added in the fourth pass (written as 1 to 4 in the request, numbered 14 to 17 here to continue the list):

14. When dodging into the walls, the motion is still in 3d (The motion should only allowed in 2d when in a wall).
15. Coin should have a direction when spawned (Similar to dodge). Right now it is only spawning in one plane. We need to make it so that the shape can be enough of an indicator to see where the coin is facing and such.
16. Dimension push (Using dimension squish on enemies) currently has a huge hitbox (Covering the entire direction in which we are using it). We should have a smaller hit box (Only enemies and projectiles close enough will be kicked into the dimension.)
17. Momentum shift is not doing anything right now. When used on enemies or projectiles, it should throw them in the opposite direction of where they are facing (Here inertia property comes - Enemies decelerate, the damage is only dealt if they crash into something in this case - Like our coin or the wall). The same should happen when used on the coin - It is not about continuous velocity, it is about deceleration in case of enemies (Coin can move but has lower deceleration because it is not actively resisting).

Added in the fifth pass:

18. Right now, Ability 4 (Field shift) is acting in the entire room's area, and is just pulling enemies into the ceiling and letting them fall. The problem is, this power is too broken and uninteractive. As such, we are changing it. The new power, gravity shift, is now this: We throw a ball in a direction, which after going a bit forward, will start pulling everything into it (When used with shift, it will push everything away from it. Think of it like a black or white hole.) People or objects closer to its center are accelerated with high force, and the range should not be massive. This can be comboed with momentum to boost the enemy's momentum further.
19. Right now, momentum has too much range. We need to change it. Reduce it a bit, instead make it more powerful. The other important thing is, if we use the momentum skill with shift, we will instead pull objects and enemies towards us.


Added in the sixth pass:

20. Gravity shifts should impact projectiles as well. They should be pulled around and their trajectories must be shifted.
21. We now need to have connected rooms and such. The rooms must be locked and we need to defeat the room's enemies. One of the enemies (Elite) will drop the next room's access.
22. We need to have a variety for Elite enemies (Key holders) - They shoot missile barrage - Slow moving but homing, multiple projectiles (Decent tracking is required).
23. We do not need to spawn a huge number of enemies. We just need to spawn some + an Elite now. Elites have special moves - Dodge: The quickly move to a new place, can be immune to damage and such when they time properly. Block: They reduce incoming damage. Attack - They use swords, missile launchers, and guns as well. Their attacks are the following - Dodge + Attack - Telegraphed well, so that it is not unfair to suddenly move closer and damage. Jump Attack - Deals high damage, but slow, during this time they cannot block or dodge. Normal attacks with guns and missiles. They cannot spam missiles continuously, they all have cooldowns.
24. Make it so that all the values (HP, cooldowns, damage numbers, every number of every character and enemy) are in a single config style file so that we can easily balance the game later. Make it so that it conforms to industry standards.
25. Gravity abilities (Skill 4) are too weak. We need to make them stronger than what they are currently.


Added in the seventh pass:

26. Elite enemy hp is too high, we need to decrease it a bit.
27. Our attacks fell down in power too much - Only 3 + 2 is making a decent amount of damage, We need to synergize other abilities as well.
28. We are not recognizing the concept of dodging with ability 1.
29. Momentum shift is not adding up to our ability meter, ult.
30. We need this to happen: Aura meter. Aura meter increases the rate of ability bar replenishment and ult. It falls down if we get hit or not get combos in.
31. The biggest problem right now is our lack of mobility and reposition. Our abilities have low range but our lack of mobility means it is difficult to quickly chain them. This means, we need to do the following - give an actual small lunge. This is a quick movement skill, similar to bloodborne dash/dodge. But this will not have iframes, and is mainly supposed to be used as a repositioning idea.

Added in the eighth pass:

32. Increase the strength of the momentum shift skill. It doesn't give enough payment for such small range.
33. Increase the strength of skill 4.
34. Right now the missiles are coming one after the other, instead we need to have missiles coming at the sametime. That way it will be more impactful.
35. New addition: Bombs and laser beams. Bombs - Enemies throw bombs at us, they go in parabolic projectiles, they will glow a bit before blowing up. We can push them away with momentum shifts, block them with shields, and even use the gravity shift on them. Laser beams are different - They blink a bit before firing lasers. Only skill 4 works on them, momentum shifts do not work for this. Coin shield works as well.

---
_Items 1 to 8 implemented with Claude Code (Claude Sonnet 5.5) on 2026-11-04, items 9 to 13 on 2026-11-07, items 14 to 17 on 2026-11-08, items 18 and 19 on 2026-11-09, items 20 to 25 on 2026-11-11, items 26 to 31 on 2026-11-14, items 32 to 35 on 2026-11-15. See [Improvements_results.md](Improvements_results.md)._
