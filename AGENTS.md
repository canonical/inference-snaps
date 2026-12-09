# Markdown formatting

Markdown files should not automatically break on 80 characters.
Instead, they should start each new sentence on a new line.
That allows for smaller and more readable diffs when editing the file.
Apply this rule only to newly created Markdown files, or paragraphs that are being edited.
Do not reformat existing paragraphs in old files.
On a feature branch, any paragraph that differs from the main branch counts as edited and may be reformatted.
When you add or change any text in a paragraph, reflow that whole paragraph so that every sentence starts on a new line.
A very long sentence may additionally be broken after a comma or another natural clause boundary, so that it stays readable.
Never break a sentence at an arbitrary column.
This also applies to single-word edits, such as adding an item to a list in a sentence.
Keep code blocks, tables, and headings unchanged.
Check the result before finishing.
