Feature: Making Dishes
  As a player
  I want to combine ingredients and tools
  So that I can create delicious dishes

  Background:
    Given the game is initialized with the dictionary

  Scenario: Making Pickled Cucumbers
    When I combine "cucumber + vinegar + salt"
    Then I should see "Pickled Cucumbers"
    And my score should increase by 10 points

  Scenario: Making Cucumber Salad with required tool
    When I combine "knife + cucumber + tomato + oil"
    Then I should see "Cucumber Salad"
    And my score should increase by 12 points

  Scenario: Making Cucumber Dip
    When I combine "blender + cucumber + yogurt + garlic"
    Then I should see "Cucumber Dip"
    And my score should increase by 14 points

  Scenario: Making Sushi Roll
    When I combine "knife + cucumber + rice + fish"
    Then I should see "Sushi Roll"
    And my score should increase by 16 points

  Scenario: Making Cucumber Bread
    When I combine "oven + bowl + cucumber + flour + egg"
    Then I should see "Cucumber Bread"
    And my score should increase by 15 points

  Scenario: Making Cucumber Gazpacho
    When I combine "blender + bowl + cucumber + yogurt + herbs"
    Then I should see "Cucumber Gazpacho"
    And my score should increase by 18 points

  Scenario: Making Cucumber Sandwich
    When I combine "knife + cucumber + bread + cream"
    Then I should see "Cucumber Sandwich"
    And my score should increase by 12 points

  Scenario: Making Cucumber Curry
    When I combine "knife + pot + cucumber + coconut-milk + onion"
    Then I should see "Cucumber Curry"
    And my score should increase by 20 points

  Scenario: Making Cucumber Spring Rolls
    When I combine "knife + cucumber + lettuce + carrot"
    Then I should see "Cucumber Spring Rolls"
    And my score should increase by 17 points

  Scenario: Making Cucumber Smoothie
    When I combine "blender + cucumber + yogurt + mint"
    Then I should see "Cucumber Smoothie"
    And my score should increase by 15 points

  Scenario: Making Stuffed Cucumbers
    When I combine "knife + bowl + cucumber + cheese + herbs"
    Then I should see "Stuffed Cucumbers"
    And my score should increase by 19 points

  Scenario: Making Cucumber Kimchi
    When I combine "knife + bowl + cucumber + garlic + pepper"
    Then I should see "Cucumber Kimchi"
    And my score should increase by 16 points

  Scenario: Making Cucumber Bruschetta
    When I combine "knife + oven + cucumber + bread + tomato"
    Then I should see "Cucumber Bruschetta"
    And my score should increase by 13 points

  Scenario: Recipe with optional ingredients
    When I combine "cucumber + vinegar + salt + sugar + garlic + dill"
    Then I should see "Pickled Cucumbers"
    And my score should increase by 10 points

  Scenario: Discovering multiple recipes
    When I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    Then I should have discovered 2 recipes
    And my total score should be 22 points
