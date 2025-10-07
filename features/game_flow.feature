Feature: Game Flow
  As a player
  I want to interact with the game system
  So that I can view my progress and get feedback

  Background:
    Given the game is initialized with the dictionary

  Scenario: Unknown word handling
    When I combine "cucumber + pizza + salt"
    Then I should see an unknown word error
    And the error should mention "pizza"
    And my score should not change

  Scenario: Multiple unknown words
    When I combine "cucumber + pizza + bacon + cheese"
    Then I should see an unknown word error
    And the error should mention "pizza"
    And the error should mention "bacon"

  Scenario: Invalid combination - no matching recipe
    When I combine "cucumber + rice"
    Then I should see a no match error
    And my score should not change

  Scenario: Empty input handling
    When I combine ""
    Then I should see an error message
    And my score should not change

  Scenario: View discovered recipes after making dishes
    When I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    Then I should have discovered 2 recipes
    And the discovered recipes should include "Pickled Cucumbers"
    And the discovered recipes should include "Cucumber Salad"

  Scenario: View score statistics
    When I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    And I see my current score
    Then my total score should be 22 points
    And I should have made 2 dishes total
    And I should have discovered 2 recipes

  Scenario: Recipe with correct capitalization
    When I combine "CUCUMBER + VINEGAR + SALT"
    Then I should see "Pickled Cucumbers"
    And my score should increase by 10 points

  Scenario: Recipe with mixed case
    When I combine "Cucumber + Vinegar + Salt"
    Then I should see "Pickled Cucumbers"
    And my score should increase by 10 points

  Scenario: Recipe with extra spaces
    When I combine "cucumber  +  vinegar  +  salt"
    Then I should see "Pickled Cucumbers"
    And my score should increase by 10 points

  Scenario: Recipe discovery order maintained
    When I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    And I combine "blender + cucumber + yogurt + garlic"
    Then the first discovered recipe should be "Pickled Cucumbers"
    And the second discovered recipe should be "Cucumber Salad"
    And the third discovered recipe should be "Cucumber Dip"

  Scenario: Session duration tracking
    When I combine "cucumber + vinegar + salt"
    Then the session should have a duration

  Scenario: Recipe attempt after failure
    When I combine "cucumber + yogurt + garlic"
    Then I should see a missing tool warning
    When I combine "blender + cucumber + yogurt + garlic"
    Then I should see "Cucumber Dip"
    And my total score should be 14 points

  Scenario: Complex game session
    When I combine "cucumber + vinegar + salt"
    And I combine "knife + cucumber + tomato + oil"
    And I combine "cucumber + vinegar + salt"
    And I combine "blender + cucumber + yogurt + garlic"
    And I combine "knife + cucumber + tomato + oil"
    Then my total score should be 43 points
    And I should have discovered 3 recipes
    And I should have made 5 dishes total

  Scenario: Recipe not discovered on failure
    When I combine "cucumber + tomato"
    Then I should have discovered 0 recipes
    When I combine "knife + cucumber + tomato + oil"
    Then I should have discovered 1 recipes
