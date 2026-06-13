/*


Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package scope

import (
	"os"
	"testing"

	"github.com/onsi/gomega"
)

func TestNewOmniClient(t *testing.T) {
	t.Run("no MAAS env should panic", func(t *testing.T) {
		g := gomega.NewGomegaWithT(t)

		f := func() {
			NewOmniClient(&ClusterScope{})
		}

		g.Expect(f).Should(gomega.Panic())
	})

	t.Run("no MAAS key should panic", func(t *testing.T) {
		g := gomega.NewGomegaWithT(t)

		os.Setenv("MAAS_ENDPOINT", "http://example.com/MAAS")
		f := func() {
			NewOmniClient(&ClusterScope{})
		}

		g.Expect(f).Should(gomega.Panic())
	})

	t.Run("no MAAS key should panic", func(t *testing.T) {
		g := gomega.NewGomegaWithT(t)

		os.Setenv("MAAS_ENDPOINT", "http://example.com/MAAS")
		os.Setenv("MAAS_API_KEY", "a:b:c")

		client := NewOmniClient(&ClusterScope{})
		g.Expect(client).ToNot(gomega.BeNil())
	})
}
