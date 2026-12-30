// Copyright © 2020 The Homeport Team
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package ytbx

import (
	"fmt"

	yamlv3 "go.yaml.in/yaml/v3"
)

// Delete removes the section identified by the path from the YAML structure
func Delete(node *yamlv3.Node, pathString string) (*yamlv3.Node, error) {
	path, err := ParsePathString(pathString, node)
	if err != nil {
		return nil, err
	}

	switch node.Kind {
	case yamlv3.DocumentNode:
		return deletePath(node.Content[0], path)

	default:
		return deletePath(node, path)
	}
}

func deletePath(node *yamlv3.Node, path Path) (*yamlv3.Node, error) {
	if len(path.PathElements) == 0 {
		return nil, fmt.Errorf("cannot delete the root of a YAML document")
	}

	parentPath := Path{
		DocumentIdx:  path.DocumentIdx,
		PathElements: path.PathElements[:len(path.PathElements)-1],
	}

	parent, err := grabByPath(node, parentPath)
	if err != nil {
		return nil, err
	}

	lastPathElement := path.PathElements[len(path.PathElements)-1]
	switch parent.Kind {
	case yamlv3.MappingNode:
		for i := 0; i < len(parent.Content); i += 2 {
			if parent.Content[i].Value == lastPathElement.Name {
				deletedNode := parent.Content[i+1]
				// Remove both the key and its value.
				parent.Content = append(parent.Content[:i], parent.Content[i+2:]...)
				return deletedNode, nil
			}
		}

		return nil, &KeyNotFoundInMapError{
			MissingKey:    lastPathElement.Name,
			AvailableKeys: listKeys(parent),
		}

	case yamlv3.SequenceNode:
		var deleteIdx int
		if lastPathElement.isSimpleListElement() {
			deleteIdx = lastPathElement.Idx
		} else {
			deleteIdx, err = getIndexByIdentifierAndName(parent, lastPathElement.Key, lastPathElement.Name)
			if err != nil {
				return nil, err
			}
		}

		if deleteIdx < 0 || deleteIdx >= len(parent.Content) {
			return nil, fmt.Errorf("provided list index %d is not in range for a list of length %d", deleteIdx, len(parent.Content))
		}
		deletedNode := parent.Content[deleteIdx]

		// delete the entry that was identified by the deletion index, since it is a
		// sequence (list), only one entry needs to be deleted
		parent.Content = append(
			parent.Content[:deleteIdx],
			parent.Content[deleteIdx+1:]...,
		)

		return deletedNode, nil
	}

	return nil, nil
}
