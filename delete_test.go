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

package ytbx_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"go.yaml.in/yaml/v3"

	"github.com/gonvenience/ytbx"
)

var _ = Describe("Delete from YAML", func() {
	var example *yaml.Node

	BeforeEach(func() {
		example = yml(assets("examples", "types.yml"))
	})

	Context("Delete path from given YAML structure", func() {
		DescribeTable("rejects invalid paths without changing the document", func(input, path, message string) {
			doc := singleDoc(input)
			deleted, err := ytbx.Delete(doc, path)
			Expect(err).To(MatchError(ContainSubstring(message)))
			Expect(deleted).To(BeNil())
			Expect(doc).To(Equal(singleDoc(input)))
		},
			Entry("missing map key", "first: one\nsecond: two\n", "/missing", "no key 'missing' found"),
			Entry("empty map", "{}", "/missing", "no key 'missing' found"),
			Entry("index past the end", "list: [a, b]", "/list/99", "index 99 is not in range"),
			Entry("negative index", "list: [a, b]", "/list/-1", "index -1 is not in range"),
			Entry("empty list", "[]", "/0", "index 0 is not in range"),
			Entry("root path", "first: one", "/", "root"),
		)

		It("should delete an entry in a map referenced by the path", func() {
			node, err := ytbx.Delete(example, "/yaml/map/before")
			Expect(err).ToNot(HaveOccurred())
			Expect(node.Value).To(BeEquivalentTo("after"))
			Expect(ytbx.IsPathInTree(example, "/yaml/map/before")).To(BeFalse())
		})

		It("should delete an entry in a simple list referenced by the path", func() {
			node, err := ytbx.Delete(example, "/yaml/simple-list/1")
			Expect(err).ToNot(HaveOccurred())
			Expect(node.Value).To(BeEquivalentTo("B"))

			list, err := ytbx.Grab(example, "/yaml/simple-list")
			Expect(err).ToNot(HaveOccurred())
			Expect(len(list.Content)).To(Equal(4))
		})

		It("should delete an entry in a named entry list referenced by the path", func() {
			node, err := ytbx.Delete(example, "/yaml/named-entry-list-using-name/name=C")
			Expect(err).ToNot(HaveOccurred())
			Expect(node).To(BeAsNode(yml(`{ name: C, foo: bar }`)))

			list, err := ytbx.Grab(example, "/yaml/named-entry-list-using-name")
			Expect(err).ToNot(HaveOccurred())
			Expect(len(list.Content)).To(Equal(4))
		})
	})
})
