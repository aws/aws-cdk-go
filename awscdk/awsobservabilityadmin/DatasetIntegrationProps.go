package awsobservabilityadmin

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Properties for a dataset integration.
//
// Example:
//   var key IKeyRef
//
//
//   observabilityadmin.NewDatasetIntegration(this, jsii.String("DatasetIntegration"), &DatasetIntegrationProps{
//   	DatasetEncryptionKey: key,
//   })
//
type DatasetIntegrationProps struct {
	// The customer managed key that the Dataset is encrypted with.
	//
	// The construct grants the execution role access to this key. It does not change the
	// Dataset's encryption.
	// Default: - no key permissions are added.
	//
	DatasetEncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"datasetEncryptionKey" yaml:"datasetEncryptionKey"`
	// Log groups that are never forwarded, even when `logGroups` selects them.
	//
	// The construct adds a statement that denies `logs:IntegrateWithDataset` on them to the
	// execution role. Must not be `LogGroupSelection.all()`.
	// Default: - no log groups are excluded.
	//
	ExcludeLogGroups LogGroupSelection `field:"optional" json:"excludeLogGroups" yaml:"excludeLogGroups"`
	// The log groups that are forwarded, apart from those in `excludeLogGroups`.
	//
	// The selection shapes the execution role's identity policy; the dataset integration resource
	// itself has no log group setting.
	// Default: - every log group in the stack's account and Region, for the role that the construct
	// creates and for a supplied role that it can modify.
	//
	LogGroups LogGroupSelection `field:"optional" json:"logGroups" yaml:"logGroups"`
	// The execution role that CloudWatch Logs assumes to forward logs and traces into the Dataset.
	//
	// It must let `logs.amazonaws.com` assume it on behalf of this integration, for example by
	// trusting the principal that `DatasetIntegration.executionRolePrincipal()` returns.
	// Default: - a role is created.
	//
	Role interface{ interfacesawsiam.IRoleRef;awsiam.IGrantable } `field:"optional" json:"role" yaml:"role"`
	// Tags for the dataset integration.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

