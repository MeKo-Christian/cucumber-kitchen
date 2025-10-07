Feature: Scoring System
  As a player
  I want to earn points for making dishes
  So that I can track my progress and achievements

  Background:
    Given the game is initialized with the dictionary

  Scenario: New dish earns full base points
    When I combine "cucumber + vinegar + salt"
    Then I should see "Pickled Cucumbers"
    And my score should increase by 10 points
    And my total score should be 10 points

  Scenario: Repeat dish earns reduced points
    When I combine "cucumber + vinegar + salt"
    And I combine "cucumber + vinegar + salt"
    Then my total score should be 13 points

  Scenario: Third time making same dish
    When I combine "cucumber + vinegar + salt"
    And I combine "cucumber + vinegar + salt"
    And I combine "cucumber + vinegar + salt"
    Then my total score should be 16 points

  Scenario: Repeat points calculation for different base values
    When I combine "knife + pot + cucumber + coconut-milk + onion"
    Then my score should increase by 20 points
    When I combine "knife + pot + cucumber + coconut-milk + onion"
    Then my score should increase by 6 points
    And my total score should be 26 points

  Scenario: Minimum 1 point for repeats
    When I combine "cucumber + vinegar + salt"
    Then my score should increase by 10 points
    When I combine "cucumber + vinegar + salt"
    Then my score should increase by 3 points

  Scenario: Score accumulation across different recipes
    When I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    And I combine "blender + cucumber + yogurt + garlic"
    Then my total score should be 36 points

  Scenario: Mixed new and repeat dishes
    When I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    And I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    Then my total score should be 29 points

  Scenario: Recipe discovery tracking
    When I combine "cucumber + vinegar + salt"
    Then I should have discovered 1 recipes
    When I combine "knife + cucumber + tomato + oil"
    Then I should have discovered 2 recipes

  Scenario: Dish count tracking
    When I combine "cucumber + vinegar + salt"
    And I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    Then I should have made 3 dishes total

  Scenario: Failed attempt does not change score
    When I combine "cucumber + tomato"
    Then my score should not change
    And my total score should be 0 points

  Scenario: Failed attempt does not count as discovered
    When I combine "cucumber + tomato"
    Then I should have discovered 0 recipes

  Scenario: High value recipe scoring
    When I combine "knife + pot + cucumber + coconut-milk + onion"
    Then my score should increase by 20 points
    And my total score should be 20 points

  Scenario: Multiple repeats with proper calculation
    When I combine "knife + cucumber + bread + cream"
    And I combine "knife + cucumber + bread + cream"
    And I combine "knife + cucumber + bread + cream"
    And I combine "knife + cucumber + bread + cream"
    Then my total score should be 24 points

  Scenario: Score persists throughout session
    When I combine "cucumber + vinegar + salt"
    And I see my current score
    And I combine "knife + cucumber + tomato + oil"
    And I see my current score
    Then my total score should be 22 points
