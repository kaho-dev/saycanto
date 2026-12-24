import { describe, expect, it } from "vitest";
import { shorterSearches } from "./shorterSearches";

describe("shorterSearches", () => {
  it.each([
    ["how much is it", ["how much", "how", "much"]],
    ["I want to go home", ["go home", "want to go", "want", "go", "home"]],
    ["Where is the toilet?", ["where", "toilet"]],
    ["café near me", ["café near", "near me", "café", "near", "me"]],
    ["cafe\u0301 near me", ["café near", "near me", "café", "near", "me"]],
    ["I'm hungry", ["hungry"]],
    ["what's your name", ["what's your", "your name", "what's", "your", "name"]],
    ["well-known", ["well", "known"]],
    ["covid19 test", ["covid19", "test"]],
    [
      "can you tell me where the nearest train station is",
      ["tell me", "me where", "nearest train", "where", "nearest", "station"],
    ],
    [
      "tea tea tea please",
      ["tea tea", "tea please", "tea tea tea", "tea tea please", "tea", "please"],
    ],
    ["I \u2764\ufe0f my home zzz", ["my home", "home zzz", "my home zzz", "my", "home", "zzz"]],
    ["\u2708\ufe0f to london zzz", ["london zzz", "london", "zzz"]],
    ["U.S. embassy", ["embassy"]],
    ["vitamin c tablets", ["vitamin c", "vitamin", "tablets"]],
  ])("offers shorter searches for %j", (query, expected) => {
    expect(shorterSearches(query)).toEqual(expected);
  });

  it.each([
    "",
    "water",
    "toilet?",
    "9 to 5",
    "廁所",
    "toilet 廁所",
    "m4 goi1",
    "M4GOI1",
    "wat*",
    "how much wat*",
    "what?is",
    "nǐ hǎo",
    "привет",
  ])("offers nothing for %j", (query) => {
    expect(shorterSearches(query)).toEqual([]);
  });

  it.each(["\u2018", "\u2019", "\u02bc", "`", "\u00b4"])("reads %j as an apostrophe", (mark) => {
    expect(shorterSearches(`what${mark}s your name`)).toEqual(
      shorterSearches("what's your name")
    );
  });
});
