describe("notes", () => {
  it("creates a note and shows it first in the list", () => {
    const title = `E2E note ${Date.now()}`;

    cy.visit("/");
    cy.get("input[name=title]").type(title);
    cy.get("textarea[name=body]").type("written by Cypress");
    cy.contains("button", "Add note").click();

    cy.get("[data-testid=note-list] li").first().should("contain.text", title);
  });
});
