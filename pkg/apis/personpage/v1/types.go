package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +genclient:noStatus
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// Network describes a Network resource
type PersonPage struct {
	// TypeMeta is the metadata for the resource, like kind and apiversion
	metav1.TypeMeta `json:",inline"`
	// ObjectMeta contains the metadata for the particular object, including
	// things like...
	//  - name
	//  - namespace
	//  - self link
	//  - labels
	//  - ... etc ...
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Spec is the custom resource spec
	Spec PersonPageSpec `json:"spec"`
}

// NetworkSpec is the spec for a Network resource
type PersonPageSpec struct {
	// Cidr and Gateway are example custom spec fields
	//
	// this is where you would put your custom resource data
	Owner           string           `json:"owner"`
	SharedPerson    []string         `json:"sharedPerson"`
	Description     string           `json:"description"`
	Env             string           `json:"env"`
	Override        Override         `json:"override"`
	ExpireDay       int              `json:"expireDay"`
	SubApplications []SubApplication `json:"subApplications"`
}
type Override struct {
	ENV []EnvVar
}
type SubApplication struct {
	Name      string `json:"name"`
	Owner     string `json:"owner"`
	Namespace string `json:"namespace"`
	Parent    string `json:"parent"`
	ImageTag  string `json:"imageTag"`
}

type EnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object

// NetworkList is a list of Network resources
type PersonPageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata"`

	Items []PersonPage `json:"items"`
}
