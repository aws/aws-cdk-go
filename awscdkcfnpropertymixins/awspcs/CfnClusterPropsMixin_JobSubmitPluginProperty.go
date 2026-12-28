package awspcs


// A job submit plugin attached to the cluster.
//
// The Slurm controller runs the plugin script each time a job is submitted, and the script can accept, modify, or reject the job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   jobSubmitPluginProperty := &JobSubmitPluginProperty{
//   	Name: jsii.String("name"),
//   	ScriptSource: &JobSubmitScriptSourceProperty{
//   		Checksum: jsii.String("checksum"),
//   		S3VersionId: jsii.String("s3VersionId"),
//   		ScriptLocation: jsii.String("scriptLocation"),
//   	},
//   	Type: jsii.String("type"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-cluster-jobsubmitplugin.html
//
type CfnClusterPropsMixin_JobSubmitPluginProperty struct {
	// The name of the plugin.
	//
	// The name must be unique within the cluster, and is also the script's filename on the controller.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-cluster-jobsubmitplugin.html#cfn-pcs-cluster-jobsubmitplugin-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The source location and integrity information for the plugin script.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-cluster-jobsubmitplugin.html#cfn-pcs-cluster-jobsubmitplugin-scriptsource
	//
	ScriptSource interface{} `field:"optional" json:"scriptSource" yaml:"scriptSource"`
	// The runtime that runs the plugin script.
	//
	// The only supported value is `STARLARK`.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-pcs-cluster-jobsubmitplugin.html#cfn-pcs-cluster-jobsubmitplugin-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

