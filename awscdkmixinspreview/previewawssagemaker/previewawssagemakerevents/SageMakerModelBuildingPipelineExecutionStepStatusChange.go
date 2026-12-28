package previewawssagemakerevents

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
)

// EventBridge event pattern for aws.sagemaker@SageMakerModelBuildingPipelineExecutionStepStatusChange.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as sagemaker_events } from '@aws-cdk/mixins-preview/aws-sagemaker';
//   const sageMakerModelBuildingPipelineExecutionStepStatusChange = new sagemaker_events.SageMakerModelBuildingPipelineExecutionStepStatusChange();
//
// Experimental.
type SageMakerModelBuildingPipelineExecutionStepStatusChange interface {
}

// The jsii proxy struct for SageMakerModelBuildingPipelineExecutionStepStatusChange
type jsiiProxy_SageMakerModelBuildingPipelineExecutionStepStatusChange struct {
	_ byte // padding
}

// Experimental.
func NewSageMakerModelBuildingPipelineExecutionStepStatusChange() SageMakerModelBuildingPipelineExecutionStepStatusChange {
	_init_.Initialize()

	j := jsiiProxy_SageMakerModelBuildingPipelineExecutionStepStatusChange{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_sagemaker.events.SageMakerModelBuildingPipelineExecutionStepStatusChange",
		nil, // no parameters
		&j,
	)

	return &j
}

// Experimental.
func NewSageMakerModelBuildingPipelineExecutionStepStatusChange_Override(s SageMakerModelBuildingPipelineExecutionStepStatusChange) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_sagemaker.events.SageMakerModelBuildingPipelineExecutionStepStatusChange",
		nil, // no parameters
		s,
	)
}

// EventBridge event pattern for SageMaker Model Building Pipeline Execution Step Status Change.
// Experimental.
func SageMakerModelBuildingPipelineExecutionStepStatusChange_EventPattern(options *SageMakerModelBuildingPipelineExecutionStepStatusChange_SageMakerModelBuildingPipelineExecutionStepStatusChangeProps) *awsevents.EventPattern {
	_init_.Initialize()

	if err := validateSageMakerModelBuildingPipelineExecutionStepStatusChange_EventPatternParameters(options); err != nil {
		panic(err)
	}
	var returns *awsevents.EventPattern

	_jsii_.StaticInvoke(
		"@aws-cdk/mixins-preview.aws_sagemaker.events.SageMakerModelBuildingPipelineExecutionStepStatusChange",
		"eventPattern",
		[]interface{}{options},
		&returns,
	)

	return returns
}

