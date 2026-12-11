package awsiot


// The configuration that determines how many retries are allowed for each failure type for a job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   jobExecutionsRetryConfigProperty := &JobExecutionsRetryConfigProperty{
//   	CriteriaList: &[]interface{}{
//   		&RetryCriteriaProperty{
//   			FailureType: jsii.String("failureType"),
//   			NumberOfRetries: jsii.Number(123),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iot-job-jobexecutionsretryconfig.html
//
type CfnJobPropsMixin_JobExecutionsRetryConfigProperty struct {
	// The list of criteria that determines how many retries are allowed for each failure type for a job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iot-job-jobexecutionsretryconfig.html#cfn-iot-job-jobexecutionsretryconfig-criterialist
	//
	CriteriaList interface{} `field:"optional" json:"criteriaList" yaml:"criteriaList"`
}

