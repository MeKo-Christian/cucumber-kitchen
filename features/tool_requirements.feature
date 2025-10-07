Feature: Tool Requirements
  As a player
  I want to be notified when I'm missing required tools
  So that I know what I need to complete a recipe

  Background:
    Given the game is initialized with the dictionary

  Scenario: Missing knife for Cucumber Salad
    When I combine "cucumber + tomato + oil"
    Then I should see a missing tool warning
    And the warning should mention "knife"
    And my score should not change

  Scenario: Missing blender for Cucumber Dip
    When I combine "cucumber + yogurt + garlic"
    Then I should see a missing tool warning
    And the warning should mention "blender"
    And my score should not change

  Scenario: Missing oven for Cucumber Bread
    When I combine "bowl + cucumber + flour + egg"
    Then I should see a missing tool warning
    And the warning should mention "oven"
    And my score should not change

  Scenario: Missing multiple tools for Cucumber Bread
    When I combine "cucumber + flour + egg"
    Then I should see a missing tool warning
    And the warning should mention "oven"
    And the warning should mention "bowl"
    And my score should not change

  Scenario: Missing pot for Cucumber Curry
    When I combine "knife + cucumber + coconut-milk + onion"
    Then I should see a missing tool warning
    And the warning should mention "pot"
    And my score should not change

  Scenario: Ingredient preparation - cucumber needs knife
    When I combine "cucumber + tomato + oil"
    Then I should see a missing tool warning
    And the warning should mention "knife"

  Scenario: Ingredient preparation - multiple ingredients need knife
    When I combine "cucumber + tomato + lettuce + oil"
    Then I should see a missing tool warning
    And the warning should mention "knife"

  Scenario: Ingredient preparation - garlic needs knife or press
    When I combine "cucumber + yogurt + garlic"
    Then I should see a missing tool warning
    And the warning should mention either "knife" or "blender"

  Scenario: Successfully using preparation tool
    When I combine "knife + cucumber + tomato + oil"
    Then I should see "Cucumber Salad"
    And my score should increase by 12 points

  Scenario: Tool not needed when no preparation required
    When I combine "cucumber + vinegar + salt"
    Then I should see "Pickled Cucumbers"
    And my score should increase by 10 points
